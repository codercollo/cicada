package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("token expired")
)

type Payload struct {
	ID        uuid.UUID `json:"id"`
	UserID    int64     `json:"user_id"`
	Role      string    `json:"role"`
	IssuedAt  time.Time `json:"iat"`
	ExpiredAt time.Time `json:"exp"`
}

type TokenMaker struct {
	key []byte
}

func NewTokenMaker(symmetricKey string) (*TokenMaker, error) {
	if len(symmetricKey) < 32 {
		return nil, fmt.Errorf("token key must be at least 32 bytes")
	}
	return &TokenMaker{key: []byte(symmetricKey)}, nil
}

func (m *TokenMaker) CreateToken(userID int64, role string, duration time.Duration) (string, *Payload, error) {
	now := time.Now().UTC()
	payload := &Payload{
		ID:        uuid.New(),
		UserID:    userID,
		Role:      role,
		IssuedAt:  now,
		ExpiredAt: now.Add(duration),
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", nil, err
	}
	sig := signHMAC(m.key, raw)
	token := "v4.local." + base64.RawURLEncoding.EncodeToString(raw) + "." + base64.RawURLEncoding.EncodeToString(sig)
	return token, payload, nil
}

func (m *TokenMaker) VerifyToken(token string) (*Payload, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 5 || parts[0] != "v4" || parts[1] != "local" {
		return nil, ErrInvalidToken
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[3])
	if err != nil {
		return nil, ErrInvalidToken
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[4])
	if err != nil {
		return nil, ErrInvalidToken
	}
	expected := signHMAC(m.key, raw)
	if !hmac.Equal(sig, expected) {
		return nil, ErrInvalidToken
	}
	var payload Payload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, ErrInvalidToken
	}
	if time.Now().UTC().After(payload.ExpiredAt) {
		return nil, ErrExpiredToken
	}
	return &payload, nil
}

func signHMAC(key, data []byte) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write(data)
	return mac.Sum(nil)
}
