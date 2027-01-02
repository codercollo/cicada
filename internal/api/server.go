package api

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/codercollo/cicada/internal/auth"
	"github.com/codercollo/cicada/internal/worker"
)

type UserDTO struct {
	ID            int64     `json:"id"`
	Email         string    `json:"email"`
	Role          string    `json:"role"`
	EmailVerified bool      `json:"email_verified"`
	CreatedAt     time.Time `json:"created_at"`
}

type ShopDTO struct {
	ID           int64      `json:"id"`
	Slug         string     `json:"slug"`
	Name         string     `json:"name"`
	Enabled      bool       `json:"enabled"`
	OwnerEpoch   int64      `json:"owner_epoch"`
	LeaseExpires *time.Time `json:"lease_expires_at,omitempty"`
}

type PageDTO struct {
	ID            int64      `json:"id"`
	ShopID        int64      `json:"shop_id"`
	URL           string     `json:"url"`
	Name          string     `json:"name"`
	PriceMinor    int64      `json:"price_minor"`
	Currency      string     `json:"currency"`
	InStock       bool       `json:"in_stock"`
	LastCheckedAt *time.Time `json:"last_checked_at,omitempty"`
}

type ObservationDTO struct {
	ID         int64     `json:"id"`
	PageID     int64     `json:"page_id"`
	PriceMinor int64     `json:"price_minor"`
	Currency   string    `json:"currency"`
	InStock    bool      `json:"in_stock"`
	ObservedAt time.Time `json:"observed_at"`
}

type WatchDTO struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	PageID    int64     `json:"page_id"`
	CreatedAt time.Time `json:"created_at"`
	Page      *PageDTO  `json:"page,omitempty"`
}

type AlertDTO struct {
	ID             int64     `json:"id"`
	WatchID        int64     `json:"watch_id"`
	Kind           string    `json:"kind"`
	ThresholdMinor *int64    `json:"threshold_minor,omitempty"`
	Currency       string    `json:"currency,omitempty"`
	Enabled        bool      `json:"enabled"`
	Armed          bool      `json:"armed"`
	CreatedAt      time.Time `json:"created_at"`
}

type AlertEventDTO struct {
	ID            int64      `json:"id"`
	AlertID       int64      `json:"alert_id"`
	ObservationID int64      `json:"observation_id"`
	Status        string     `json:"status"`
	QueuedAt      *time.Time `json:"queued_at,omitempty"`
	SentAt        *time.Time `json:"sent_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

var (
	ErrNotFound     = errors.New("not found")
	ErrForbidden    = errors.New("forbidden")
	ErrConflict     = errors.New("conflict")
	ErrInvalidInput = errors.New("invalid input")
	ErrBadRequest   = ErrInvalidInput
)

type APIService interface {
	RegisterUser(ctx context.Context, email, password string) (UserDTO, error)
	Login(ctx context.Context, email, password, userAgent, clientIP string) (string, string, string, UserDTO, error)
	VerifyEmail(ctx context.Context, id int64, secret string) (bool, error)

	ListShops(ctx context.Context) ([]ShopDTO, error)
	ListPages(ctx context.Context, shopID, cursor int64, limit int32) ([]PageDTO, int64, error)
	GetPageHistory(ctx context.Context, userID, pageID, cursor int64, limit int32) ([]ObservationDTO, int64, error)

	CreateWatch(ctx context.Context, userID, pageID int64) (WatchDTO, error)
	CreateWatchByURL(ctx context.Context, userID int64, rawURL string) (WatchDTO, error)
	ListWatches(ctx context.Context, userID, cursor int64, limit int32) ([]WatchDTO, int64, error)
	DeleteWatch(ctx context.Context, userID, watchID int64) error

	CreateAlert(ctx context.Context, userID, watchID int64, kind string, thresholdMinor *int64, currency string) (AlertDTO, error)
	UpdateAlert(ctx context.Context, userID, alertID int64, thresholdMinor *int64, currency *string, enabled *bool, armed *bool) (AlertDTO, error)
	DeleteAlert(ctx context.Context, userID, alertID int64) error
	ListAlertEvents(ctx context.Context, userID, cursor int64, limit int32) ([]AlertEventDTO, int64, error)
}

type Server struct {
	tokens      *auth.TokenMaker
	distributor worker.TaskDistributor
	service     APIService
}

func NewServer(tokens *auth.TokenMaker, distributor worker.TaskDistributor, service APIService) (*Server, error) {
	if tokens == nil {
		return nil, fmt.Errorf("token maker is required")
	}
	if service == nil {
		service = NewMemoryService()
	}
	return &Server{
		tokens:      tokens,
		distributor: distributor,
		service:     service,
	}, nil
}

// MemoryService provides an in-memory reference implementation for unit tests and local dev.
type MemoryService struct {
	mu           sync.RWMutex
	nextUserID   int64
	nextWatchID  int64
	nextAlertID  int64
	nextObsID    int64
	usersByEmail map[string]memoryUser
	usersByID    map[int64]UserDTO
	shops        []ShopDTO
	pages        map[int64]PageDTO
	history      map[int64][]ObservationDTO
	watches      map[int64]WatchDTO
	alerts       map[int64]AlertDTO
	events       []AlertEventDTO
}

type memoryUser struct {
	dto          UserDTO
	passwordHash string
}

func NewMemoryService() *MemoryService {
	p1 := int64(4999)
	p2 := int64(12900)
	now := time.Now().UTC()
	return &MemoryService{
		nextUserID:   1,
		nextWatchID:  1,
		nextAlertID:  1,
		nextObsID:    2,
		usersByEmail: make(map[string]memoryUser),
		usersByID:    make(map[int64]UserDTO),
		shops: []ShopDTO{
			{ID: 1, Slug: "shopa", Name: "Shop A", OwnerEpoch: 1},
			{ID: 2, Slug: "shopb", Name: "Shop B", OwnerEpoch: 1},
			{ID: 3, Slug: "shopc", Name: "Shop C", OwnerEpoch: 1},
		},
		pages: map[int64]PageDTO{
			1: {ID: 1, ShopID: 1, URL: "https://shopa.example/item-1", Name: "Widget A", PriceMinor: p1, Currency: "USD", InStock: true, LastCheckedAt: &now},
			2: {ID: 2, ShopID: 2, URL: "https://shopb.example/item-2", Name: "Widget B", PriceMinor: p2, Currency: "USD", InStock: false, LastCheckedAt: &now},
		},
		history: map[int64][]ObservationDTO{
			1: {{ID: 1, PageID: 1, PriceMinor: p1, Currency: "USD", InStock: true, ObservedAt: now}},
		},
		watches: make(map[int64]WatchDTO),
		alerts:  make(map[int64]AlertDTO),
	}
}
