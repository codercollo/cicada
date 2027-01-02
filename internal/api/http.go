package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"google.golang.org/grpc/metadata"
)

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	register := func(prefix string) {
		mux.HandleFunc("POST "+prefix+"/users", s.handleRegister)
		mux.HandleFunc("POST "+prefix+"/users/verify", s.handleVerifyEmail)
		mux.HandleFunc("GET "+prefix+"/users/verify", s.handleVerifyEmail)
		mux.HandleFunc("POST "+prefix+"/sessions", s.handleLogin)
		mux.HandleFunc("POST "+prefix+"/users/login", s.handleLogin)

		mux.Handle("GET "+prefix+"/shops", s.requireAuth(http.HandlerFunc(s.handleListShops)))
		mux.Handle("GET "+prefix+"/pages", s.requireAuth(http.HandlerFunc(s.handleListPages)))
		mux.Handle("GET "+prefix+"/pages/{id}/history", s.requireAuth(http.HandlerFunc(s.handleGetPageHistory)))
		mux.Handle("GET "+prefix+"/admin/crawl-health", s.requireAdmin(http.HandlerFunc(s.handleCrawlHealth)))
		mux.Handle("POST "+prefix+"/shops", s.requireAdmin(http.HandlerFunc(s.handleCreateShop)))
		mux.Handle("PATCH "+prefix+"/shops/{id}", s.requireAdmin(http.HandlerFunc(s.handleUpdateShop)))

		mux.Handle("POST "+prefix+"/watches", s.requireAuth(http.HandlerFunc(s.handleCreateWatch)))
		mux.Handle("GET "+prefix+"/watches", s.requireAuth(http.HandlerFunc(s.handleListWatches)))
		mux.Handle("DELETE "+prefix+"/watches/{id}", s.requireAuth(http.HandlerFunc(s.handleDeleteWatch)))

		mux.Handle("POST "+prefix+"/alerts", s.requireAuth(http.HandlerFunc(s.handleCreateAlert)))
		mux.Handle("PATCH "+prefix+"/alerts/{id}", s.requireAuth(http.HandlerFunc(s.handleUpdateAlert)))
		mux.Handle("DELETE "+prefix+"/alerts/{id}", s.requireAuth(http.HandlerFunc(s.handleDeleteAlert)))
		mux.Handle("GET "+prefix+"/alert-events", s.requireAuth(http.HandlerFunc(s.handleListAlertEvents)))
	}

	register("/v1")
	register("/api/v1")

	return withCORS(mux)
}

func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			writeError(w, http.StatusUnauthorized, "missing bearer token")
			return
		}
		token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		payload, err := s.tokens.VerifyToken(token)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}
		ctx := metadata.NewIncomingContext(r.Context(), metadata.Pairs("authorization", authHeader))
		ctx = context.WithValue(ctx, authContextKey{}, AuthPrincipal{UserID: payload.UserID, Role: payload.Role})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func decodeJSON(r *http.Request, dst any) error {
	defer func() { _ = r.Body.Close() }()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func writeJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, statusCode int, message string) {
	writeJSON(w, statusCode, map[string]string{"error": message})
}

func writeDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrForbidden):
		writeError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrConflict):
		writeError(w, http.StatusConflict, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func parseIDParam(raw string) (int64, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || id <= 0 {
		return 0, ErrInvalidInput
	}
	return id, nil
}

func parseCursor(raw string) int64 {
	v, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || v < 0 {
		return 0
	}
	return v
}

func parseLimit(raw string) int32 {
	v, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 32)
	if err != nil || v <= 0 {
		return 20
	}
	if v > 100 {
		return 100
	}
	return int32(v)
}
