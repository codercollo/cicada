package api

import (
	"context"
	"net/http"
	"time"
)

type ShopHealthDTO struct {
	ShopID            int64     `json:"shop_id"`
	Slug              string    `json:"slug"`
	ConsecutiveErrors int       `json:"consecutive_errors"`
	ParseFailures     int       `json:"parse_failures"`
	AlertsPaused      bool      `json:"alerts_paused"`
	LastError         string    `json:"last_error,omitempty"`
	LastCheckedAt     time.Time `json:"last_checked_at"`
	LagSeconds        int64     `json:"lag_seconds"`
}

type AdminService interface {
	ListCrawlHealth(ctx context.Context) ([]ShopHealthDTO, error)
	CreateShop(ctx context.Context, hostname, adapterKey, currency string, enabled bool, minDelayMS int32) (ShopDTO, error)
	SetShopEnabled(ctx context.Context, shopID int64, enabled bool) (ShopDTO, error)
}

func (s *Server) handleCreateShop(w http.ResponseWriter, r *http.Request) {
	adminSvc, ok := s.service.(AdminService)
	if !ok {
		writeError(w, http.StatusNotImplemented, "admin shop management not configured")
		return
	}
	var req struct {
		Hostname   string `json:"hostname"`
		AdapterKey string `json:"adapter_key"`
		Currency   string `json:"currency"`
		Enabled    *bool  `json:"enabled,omitempty"`
		MinDelayMS int32  `json:"min_delay_ms"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	shop, err := adminSvc.CreateShop(r.Context(), req.Hostname, req.AdapterKey, req.Currency, enabled, req.MinDelayMS)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, shop)
}

func (s *Server) requireAdmin(next http.Handler) http.Handler {
	return s.requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal, ok := PrincipalFromContext(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		if principal.Role != "admin" {
			writeError(w, http.StatusForbidden, "admin role required")
			return
		}
		next.ServeHTTP(w, r)
	}))
}

func (s *Server) handleCrawlHealth(w http.ResponseWriter, r *http.Request) {
	adminSvc, ok := s.service.(AdminService)
	if !ok {
		writeJSON(w, http.StatusOK, map[string]any{"shops": []ShopHealthDTO{}})
		return
	}
	health, err := adminSvc.ListCrawlHealth(r.Context())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"shops": health})
}

func (s *Server) handleUpdateShop(w http.ResponseWriter, r *http.Request) {
	adminSvc, ok := s.service.(AdminService)
	if !ok {
		writeError(w, http.StatusNotImplemented, "admin shop management not configured")
		return
	}
	shopID, err := parseIDParam(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid shop id")
		return
	}
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	shop, err := adminSvc.SetShopEnabled(r.Context(), shopID, req.Enabled)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, shop)
}
