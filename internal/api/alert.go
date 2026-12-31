package api

import (
	"context"
	"fmt"
	"net/http"
)

type createAlertRequest struct {
	WatchID        int64  `json:"watch_id"`
	Kind           string `json:"kind"`
	ThresholdMinor *int64 `json:"threshold_minor,omitempty"`
	Currency       string `json:"currency,omitempty"`
}

type updateAlertRequest struct {
	ThresholdMinor *int64  `json:"threshold_minor,omitempty"`
	Currency       *string `json:"currency,omitempty"`
	Enabled        *bool   `json:"enabled,omitempty"`
	Armed          *bool   `json:"armed,omitempty"`
}

func (s *Server) handleCreateAlert(w http.ResponseWriter, r *http.Request) {
	principal, ok := PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req createAlertRequest
	if err := decodeJSON(r, &req); err != nil || req.WatchID <= 0 || req.Kind == "" {
		writeError(w, http.StatusBadRequest, "watch_id and kind required")
		return
	}
	dto, err := s.service.CreateAlert(r.Context(), principal.UserID, req.WatchID, req.Kind, req.ThresholdMinor, req.Currency)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, dto)
}

func (s *Server) handleUpdateAlert(w http.ResponseWriter, r *http.Request) {
	principal, ok := PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	alertID, err := parseIDParam(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid alert id")
		return
	}
	var req updateAlertRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	dto, err := s.service.UpdateAlert(r.Context(), principal.UserID, alertID, req.ThresholdMinor, req.Currency, req.Enabled, req.Armed)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dto)
}

func (s *Server) handleDeleteAlert(w http.ResponseWriter, r *http.Request) {
	principal, ok := PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	alertID, err := parseIDParam(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid alert id")
		return
	}
	if err := s.service.DeleteAlert(r.Context(), principal.UserID, alertID); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleListAlertEvents(w http.ResponseWriter, r *http.Request) {
	principal, ok := PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	cursor := parseCursor(r.URL.Query().Get("cursor"))
	limit := parseLimit(r.URL.Query().Get("limit"))

	events, nextCursor, err := s.service.ListAlertEvents(r.Context(), principal.UserID, cursor, limit)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"events":      events,
		"next_cursor": nextCursor,
	})
}

func (m *MemoryService) CreateAlert(_ context.Context, userID, watchID int64, kind string, thresholdMinor *int64, currency string) (AlertDTO, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	watch, ok := m.watches[watchID]
	if !ok {
		return AlertDTO{}, fmt.Errorf("%w: watch not found", ErrNotFound)
	}
	if watch.UserID != userID {
		return AlertDTO{}, ErrForbidden
	}
	dto := AlertDTO{
		ID:             m.nextAlertID,
		WatchID:        watchID,
		Kind:           kind,
		ThresholdMinor: thresholdMinor,
		Currency:       currency,
		Enabled:        true,
		Armed:          true,
	}
	m.nextAlertID++
	m.alerts[dto.ID] = dto
	return dto, nil
}

func (m *MemoryService) UpdateAlert(_ context.Context, userID, alertID int64, thresholdMinor *int64, currency *string, enabled *bool, armed *bool) (AlertDTO, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	dto, ok := m.alerts[alertID]
	if !ok {
		return AlertDTO{}, ErrNotFound
	}
	watch, ok := m.watches[dto.WatchID]
	if !ok || watch.UserID != userID {
		return AlertDTO{}, ErrForbidden
	}
	if thresholdMinor != nil {
		dto.ThresholdMinor = thresholdMinor
	}
	if currency != nil {
		dto.Currency = *currency
	}
	if enabled != nil {
		dto.Enabled = *enabled
	}
	if armed != nil {
		dto.Armed = *armed
	}
	m.alerts[alertID] = dto
	return dto, nil
}

func (m *MemoryService) DeleteAlert(_ context.Context, userID, alertID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	dto, ok := m.alerts[alertID]
	if !ok {
		return ErrNotFound
	}
	watch, ok := m.watches[dto.WatchID]
	if !ok || watch.UserID != userID {
		return ErrForbidden
	}
	delete(m.alerts, alertID)
	return nil
}

func (m *MemoryService) ListAlertEvents(_ context.Context, userID, cursor int64, limit int32) ([]AlertEventDTO, int64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	out := make([]AlertEventDTO, 0)
	var lastID int64
	for _, ev := range m.events {
		al, ok := m.alerts[ev.AlertID]
		if !ok {
			continue
		}
		w, ok := m.watches[al.WatchID]
		if !ok || w.UserID != userID {
			continue
		}
		if ev.ID > cursor {
			out = append(out, ev)
			lastID = ev.ID
			if int32(len(out)) >= limit {
				break
			}
		}
	}
	return out, lastID, nil
}
