package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/codercollo/cicada/internal/api"
	"github.com/codercollo/cicada/internal/auth"
	"github.com/stretchr/testify/require"
)

func TestAPI_RegisterLoginWatchAlertFlow(t *testing.T) {
	maker, err := auth.NewTokenMaker("0123456789abcdef0123456789abcdef")
	require.NoError(t, err)
	srv, err := api.NewServer(maker, nil, api.NewMemoryService())
	require.NoError(t, err)
	h := srv.Handler()

	// Register
	body, _ := json.Marshal(map[string]string{"email": "user@example.com", "password": "password123"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, http.StatusCreated, rec.Code)

	// Login
	req = httptest.NewRequest(http.MethodPost, "/api/v1/users/login", bytes.NewReader(body))
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var authRes struct {
		AccessToken string `json:"access_token"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &authRes))
	require.NotEmpty(t, authRes.AccessToken)

	// Verify token parses cleanly.
	payload, err := maker.VerifyToken(authRes.AccessToken)
	require.NoError(t, err)
	require.Greater(t, payload.UserID, int64(0))
	require.WithinDuration(t, time.Now().UTC().Add(15*time.Minute), payload.ExpiredAt, 5*time.Second)

	// Create watch
	wBody, _ := json.Marshal(map[string]int64{"page_id": 1})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/watches", bytes.NewReader(wBody))
	req.Header.Set("Authorization", "Bearer "+authRes.AccessToken)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, http.StatusCreated, rec.Code)

	var watchRes struct {
		ID int64 `json:"id"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &watchRes))

	// Create alert
	threshold := int64(4500)
	aBody, _ := json.Marshal(map[string]any{
		"watch_id":        watchRes.ID,
		"kind":            "price_below",
		"threshold_minor": threshold,
		"currency":        "USD",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/alerts", bytes.NewReader(aBody))
	req.Header.Set("Authorization", "Bearer "+authRes.AccessToken)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	require.Equal(t, http.StatusCreated, rec.Code)
}
