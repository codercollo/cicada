package api

import (
	"context"
	"net/http"
)

func (s *Server) handleListShops(w http.ResponseWriter, r *http.Request) {
	shops, err := s.service.ListShops(r.Context())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"shops": shops})
}

func (s *Server) handleListPages(w http.ResponseWriter, r *http.Request) {
	shopID, err := parseIDParam(r.URL.Query().Get("shop_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid shop_id")
		return
	}
	cursor := parseCursor(r.URL.Query().Get("cursor"))
	limit := parseLimit(r.URL.Query().Get("limit"))

	pages, nextCursor, err := s.service.ListPages(r.Context(), shopID, cursor, limit)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"pages":       pages,
		"next_cursor": nextCursor,
	})
}

func (s *Server) handleGetPageHistory(w http.ResponseWriter, r *http.Request) {
	principal, ok := PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	pageID, err := parseIDParam(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid page id")
		return
	}
	cursor := parseCursor(r.URL.Query().Get("cursor"))
	limit := parseLimit(r.URL.Query().Get("limit"))

	obs, nextCursor, err := s.service.GetPageHistory(r.Context(), principal.UserID, pageID, cursor, limit)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"observations": obs,
		"next_cursor":  nextCursor,
	})
}

func (m *MemoryService) ListShops(_ context.Context) ([]ShopDTO, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	out := make([]ShopDTO, len(m.shops))
	copy(out, m.shops)
	return out, nil
}

func (m *MemoryService) ListPages(_ context.Context, shopID, cursor int64, limit int32) ([]PageDTO, int64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	out := make([]PageDTO, 0)
	var lastID int64
	for _, p := range m.pages {
		if p.ShopID == shopID && p.ID > cursor {
			out = append(out, p)
			if p.ID > lastID {
				lastID = p.ID
			}
			if int32(len(out)) >= limit {
				break
			}
		}
	}
	return out, lastID, nil
}

func (m *MemoryService) GetPageHistory(_ context.Context, userID, pageID, cursor int64, limit int32) ([]ObservationDTO, int64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	owned := false
	for _, watch := range m.watches {
		if watch.UserID == userID && watch.PageID == pageID {
			owned = true
			break
		}
	}
	if !owned {
		return nil, 0, ErrForbidden
	}

	src := m.history[pageID]
	out := make([]ObservationDTO, 0)
	var lastID int64
	for _, o := range src {
		if o.ID > cursor {
			out = append(out, o)
			lastID = o.ID
			if int32(len(out)) >= limit {
				break
			}
		}
	}
	return out, lastID, nil
}
