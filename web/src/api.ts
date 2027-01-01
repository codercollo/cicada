const API_BASE = (import.meta.env.VITE_API_BASE as string | undefined) ?? '/v1'

export interface UserDTO {
  id: number
  email: string
  role: string
  email_verified: boolean
  created_at: string
}

export interface SessionResponse {
  session_id: string
  access_token: string
  refresh_token: string
  user: UserDTO
}

export interface RenewTokenResponse {
  access_token: string
}

export interface ShopDTO {
  id: number
  slug: string
  name: string
  owner_epoch: number
}

export interface PageDTO {
  id: number
  shop_id: number
  url: string
  name: string
  price_minor: number
  currency: string
  in_stock: boolean
  last_checked_at?: string
}

export interface ObservationDTO {
  id: number
  page_id: number
  price_minor: number
  currency: string
  in_stock: boolean
  observed_at: string
}

export interface WatchDTO {
  id: number
  user_id: number
  page_id: number
  created_at: string
  page?: PageDTO
}

export interface AlertDTO {
  id: number
  watch_id: number
  kind: string
  threshold_minor?: number
  currency?: string
  enabled: boolean
  armed: boolean
}

export interface AlertEventDTO {
  id: number
  alert_id: number
  observation_id: number
  status: string
  created_at: string
}

const ACCESS_TOKEN_KEY = 'cicada_access_token'
const REFRESH_TOKEN_KEY = 'cicada_refresh_token'
const SESSION_ID_KEY = 'cicada_session_id'

export function getToken(): string | null {
  return localStorage.getItem(ACCESS_TOKEN_KEY)
}

export function setToken(token: string | null): void {
  if (token) {
    localStorage.setItem(ACCESS_TOKEN_KEY, token)
  } else {
    localStorage.removeItem(ACCESS_TOKEN_KEY)
  }
}

export function setSession(
  session: Pick<SessionResponse, 'session_id' | 'access_token' | 'refresh_token'> | null,
): void {
  if (!session) {
    localStorage.removeItem(SESSION_ID_KEY)
    localStorage.removeItem(ACCESS_TOKEN_KEY)
    localStorage.removeItem(REFRESH_TOKEN_KEY)
    return
  }
  localStorage.setItem(SESSION_ID_KEY, session.session_id)
  localStorage.setItem(ACCESS_TOKEN_KEY, session.access_token)
  localStorage.setItem(REFRESH_TOKEN_KEY, session.refresh_token)
}

export function getSessionId(): string | null {
  return localStorage.getItem(SESSION_ID_KEY)
}

export function getRefreshToken(): string | null {
  return localStorage.getItem(REFRESH_TOKEN_KEY)
}

async function request<T>(
  path: string,
  init: RequestInit = {},
  bearerOverride?: string,
): Promise<T> {
  const headers = new Headers(init.headers)
  headers.set('Content-Type', 'application/json')
  const token = bearerOverride ?? getToken()
  if (token) {
    headers.set('Authorization', `Bearer ${token}`)
  }

  const res = await fetch(`${API_BASE}${path}`, { ...init, headers })
  if (!res.ok) {
    const body = (await res.json().catch(() => ({ error: res.statusText }))) as { error?: string }
    throw new Error(body.error ?? `request failed (${res.status})`)
  }
  if (res.status === 204) {
    return undefined as T
  }
  return (await res.json()) as T
}

export function formatMoney(minor: number, currency = 'USD'): string {
  const amount = minor / 100
  return new Intl.NumberFormat(undefined, {
    style: 'currency',
    currency,
  }).format(amount)
}

export const api = {
  register: (email: string, password: string) =>
    request<UserDTO>('/users', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    }),
  verifyEmail: (id: number, secret: string) =>
    request<{ verified: boolean }>('/users/verify', {
      method: 'POST',
      body: JSON.stringify({ id, secret }),
    }),
  login: (email: string, password: string) =>
    request<SessionResponse>('/sessions', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    }),
  renewToken: (refreshToken = getRefreshToken()) =>
    request<RenewTokenResponse>('/tokens/renew', { method: 'POST' }, refreshToken ?? undefined),
  revokeSession: (sessionId = getSessionId()) =>
    request<void>(`/sessions/${sessionId}`, { method: 'DELETE' }),
  listShops: () => request<{ shops: ShopDTO[] }>('/shops'),
  getPage: (pageId: number) => request<PageDTO>(`/pages/${pageId}`),
  getPageHistory: (pageId: number, cursor = 0, limit = 50) =>
    request<{ observations: ObservationDTO[]; next_cursor: number }>(
      `/pages/${pageId}/history?cursor=${cursor}&limit=${limit}`,
    ),
  createWatch: (url: string) =>
    request<WatchDTO>('/watches', {
      method: 'POST',
      body: JSON.stringify({ url }),
    }),
  listWatches: (cursor = 0, limit = 50) =>
    request<{ watches: WatchDTO[]; next_cursor: number }>(
      `/watches?cursor=${cursor}&limit=${limit}`,
    ),
  deleteWatch: (watchId: number) => request<void>(`/watches/${watchId}`, { method: 'DELETE' }),
  createAlert: (payload: {
    watch_id: number
    kind: string
    threshold_minor?: number
    currency?: string
  }) =>
    request<AlertDTO>('/alerts', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
  updateAlert: (
    alertId: number,
    payload: { enabled?: boolean; armed?: boolean; threshold_minor?: number },
  ) =>
    request<AlertDTO>(`/alerts/${alertId}`, {
      method: 'PATCH',
      body: JSON.stringify(payload),
    }),
  deleteAlert: (alertId: number) => request<void>(`/alerts/${alertId}`, { method: 'DELETE' }),
  listAlertEvents: (cursor = 0, limit = 50) =>
    request<{ events: AlertEventDTO[]; next_cursor: number }>(
      `/alert-events?cursor=${cursor}&limit=${limit}`,
    ),
}
