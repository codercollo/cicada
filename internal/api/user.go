package api

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/codercollo/cicada/internal/auth"
	"github.com/google/uuid"
)

type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type authResponse struct {
	SessionID    string  `json:"session_id"`
	AccessToken  string  `json:"access_token"`
	RefreshToken string  `json:"refresh_token"`
	User         UserDTO `json:"user"`
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if req.Email == "" || len(req.Password) < 8 {
		writeError(w, http.StatusBadRequest, "email and password (min 8 chars) required")
		return
	}

	user, err := s.service.RegisterUser(r.Context(), req.Email, req.Password)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, user)
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	sessionID, accessTok, refreshTok, user, err := s.service.Login(
		r.Context(),
		strings.ToLower(strings.TrimSpace(req.Email)),
		req.Password,
		r.UserAgent(),
		r.RemoteAddr,
	)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, authResponse{
		SessionID:    sessionID,
		AccessToken:  accessTok,
		RefreshToken: refreshTok,
		User:         user,
	})
}

func (s *Server) handleVerifyEmail(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r.URL.Query().Get("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid verification id")
		return
	}
	secret := strings.TrimSpace(r.URL.Query().Get("secret"))
	if secret == "" {
		writeError(w, http.StatusBadRequest, "missing secret")
		return
	}
	ok, err := s.service.VerifyEmail(r.Context(), id, secret)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"verified": ok})
}

func (m *MemoryService) RegisterUser(_ context.Context, email, password string) (UserDTO, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.usersByEmail[email]; exists {
		return UserDTO{}, fmt.Errorf("%w: email already registered", ErrConflict)
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return UserDTO{}, err
	}
	dto := UserDTO{
		ID:        m.nextUserID,
		Email:     email,
		Role:      "user",
		CreatedAt: time.Now().UTC(),
	}
	m.nextUserID++
	m.usersByEmail[email] = memoryUser{dto: dto, passwordHash: hash}
	m.usersByID[dto.ID] = dto
	return dto, nil
}

func (m *MemoryService) Login(_ context.Context, email, password, _, _ string) (string, string, string, UserDTO, error) {
	m.mu.RLock()
	rec, ok := m.usersByEmail[email]
	m.mu.RUnlock()
	if !ok || auth.CheckPassword(password, rec.passwordHash) != nil {
		return "", "", "", UserDTO{}, fmt.Errorf("%w: invalid credentials", ErrForbidden)
	}
	maker, err := auth.NewTokenMaker("0123456789abcdef0123456789abcdef")
	if err != nil {
		return "", "", "", UserDTO{}, err
	}
	accessTok, _, err := maker.CreateToken(rec.dto.ID, rec.dto.Role, 15*time.Minute)
	if err != nil {
		return "", "", "", UserDTO{}, err
	}
	refreshTok, _, err := maker.CreateToken(rec.dto.ID, rec.dto.Role, 24*time.Hour)
	if err != nil {
		return "", "", "", UserDTO{}, err
	}
	return uuid.NewString(), accessTok, refreshTok, rec.dto, nil
}

func (m *MemoryService) VerifyEmail(_ context.Context, id int64, _ string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	u, ok := m.usersByID[id]
	if !ok {
		return false, ErrNotFound
	}
	u.EmailVerified = true
	m.usersByID[id] = u
	m.usersByEmail[u.Email] = memoryUser{dto: u, passwordHash: m.usersByEmail[u.Email].passwordHash}
	return true, nil
}
