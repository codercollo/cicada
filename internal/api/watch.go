package api

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

type createWatchRequest struct {
	PageID int64 `json:"page_id"`
}

func (s *Server) handleCreateWatch(w http.ResponseWriter, r *http.Request) {
	principal, ok := PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req createWatchRequest
	if err := decodeJSON(r, &req); err != nil || req.PageID <= 0 {
		writeError(w, http.StatusBadRequest, "valid page_id required")
		return
	}
	watch, err := s.service.CreateWatch(r.Context(), principal.UserID, req.PageID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, watch)
}

func (s *Server) handleListWatches(w http.ResponseWriter, r *http.Request) {
	principal, ok := PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	cursor := parseCursor(r.URL.Query().Get("cursor"))
	limit := parseLimit(r.URL.Query().Get("limit"))

	watches, nextCursor, err := s.service.ListWatches(r.Context(), principal.UserID, cursor, limit)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"watches":     watches,
		"next_cursor": nextCursor,
	})
}

func (s *Server) handleDeleteWatch(w http.ResponseWriter, r *http.Request) {
	principal, ok := PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	watchID, err := parseIDParam(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid watch id")
		return
	}
	if err := s.service.DeleteWatch(r.Context(), principal.UserID, watchID); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (m *MemoryService) CreateWatch(_ context.Context, userID, pageID int64) (WatchDTO, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	page, ok := m.pages[pageID]
	if !ok {
		return WatchDTO{}, fmt.Errorf("%w: page not found", ErrNotFound)
	}
	for _, w := range m.watches {
		if w.UserID == userID && w.PageID == pageID {
			return w, nil
		}
	}
	dto := WatchDTO{
		ID:        m.nextWatchID,
		UserID:    userID,
		PageID:    pageID,
		CreatedAt: time.Now().UTC(),
		Page:      &page,
	}
	m.nextWatchID++
	m.watches[dto.ID] = dto
	return dto, nil
}

func (m *MemoryService) ListWatches(_ context.Context, userID, cursor int64, limit int32) ([]WatchDTO, int64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	out := make([]WatchDTO, 0)
	var lastID int64
	for _, w := range m.watches {
		if w.UserID == userID && w.ID > cursor {
			out = append(out, w)
			if w.ID > lastID {
				lastID = w.ID
			}
			if int32(len(out)) >= limit {
				break
			}
		}
	}
	return out, lastID, nil
}

func (m *MemoryService) DeleteWatch(_ context.Context, userID, watchID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	w, ok := m.watches[watchID]
	if !ok {
		return ErrNotFound
	}
	if w.UserID != userID {
		return ErrForbidden
	}
	delete(m.watches, watchID)
	return nil
}
