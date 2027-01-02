package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/codercollo/cicada/internal/auth"
	"github.com/codercollo/cicada/internal/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PGService struct {
	pool   *pgxpool.Pool
	store  db.Store
	tokens *auth.TokenMaker
}

var (
	_ APIService   = (*PGService)(nil)
	_ AdminService = (*PGService)(nil)
)

func NewPGService(pool *pgxpool.Pool, store db.Store, tokens ...*auth.TokenMaker) *PGService {
	var maker *auth.TokenMaker
	if len(tokens) > 0 {
		maker = tokens[0]
	}
	return &PGService{pool: pool, store: store, tokens: maker}
}

func randomHexToken(nBytes int) (string, error) {
	buf := make([]byte, nBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func normalizeLimit(limit int32) int32 {
	if limit <= 0 || limit > 100 {
		return 25
	}
	return limit
}

func normalizeCurrency(currency string) (string, error) {
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if len(currency) != 3 {
		return "", ErrInvalidInput
	}
	return currency, nil
}

func nullableTime(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	t := value.UTC()
	return &t
}

func (s *PGService) RegisterUser(ctx context.Context, email, password string) (UserDTO, error) {
	normEmail := strings.ToLower(strings.TrimSpace(email))
	if normEmail == "" || len(password) < 8 {
		return UserDTO{}, ErrBadRequest
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return UserDTO{}, err
	}

	var u UserDTO
	err = s.pool.QueryRow(ctx, `
		INSERT INTO users (email, hashed_password, role, email_verified)
		VALUES ($1, $2, 'user', false)
		RETURNING id, email, role::text, email_verified, created_at
	`, normEmail, hash).Scan(&u.ID, &u.Email, &u.Role, &u.EmailVerified, &u.CreatedAt)
	if err != nil {
		if strings.Contains(err.Error(), "23505") {
			return UserDTO{}, ErrConflict
		}
		return UserDTO{}, err
	}
	return u, nil
}

func (s *PGService) Login(
	ctx context.Context,
	email, password, userAgent, clientIP string,
) (string, string, string, UserDTO, error) {
	var (
		u        UserDTO
		hashedPW string
	)
	err := s.pool.QueryRow(ctx, `
		SELECT id, email, hashed_password, role::text, email_verified, created_at
		FROM users
		WHERE email = lower(trim($1))
	`, email).Scan(&u.ID, &u.Email, &hashedPW, &u.Role, &u.EmailVerified, &u.CreatedAt)
	if err != nil {
		return "", "", "", UserDTO{}, ErrForbidden
	}
	if err := auth.CheckPassword(password, hashedPW); err != nil {
		return "", "", "", UserDTO{}, ErrForbidden
	}

	if s.tokens == nil {
		return "", "", "", UserDTO{}, fmt.Errorf("token maker is required")
	}
	accessToken, _, err := s.tokens.CreateToken(u.ID, u.Role, 15*time.Minute)
	if err != nil {
		return "", "", "", UserDTO{}, err
	}
	refreshToken, _, err := s.tokens.CreateToken(u.ID, u.Role, 7*24*time.Hour)
	if err != nil {
		return "", "", "", UserDTO{}, err
	}
	sessionID := uuid.New()
	refreshHash := sha256.Sum256([]byte(refreshToken))

	expiresAt := time.Now().UTC().Add(7 * 24 * time.Hour)
	_, err = s.pool.Exec(ctx, `
		INSERT INTO sessions (id, user_id, refresh_token_hash, user_agent, client_ip, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, sessionID, u.ID, refreshHash[:], userAgent, clientIP, expiresAt)
	if err != nil {
		return "", "", "", UserDTO{}, err
	}

	return sessionID.String(), accessToken, refreshToken, u, nil
}

func (s *PGService) VerifyEmail(ctx context.Context, id int64, secret string) (bool, error) {
	if id <= 0 || strings.TrimSpace(secret) == "" {
		return false, ErrBadRequest
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE users
		SET email_verified = true
		WHERE id = $1
	`, id)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (s *PGService) ListShops(ctx context.Context) ([]ShopDTO, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, adapter_key, hostname, enabled, assignment_epoch
		FROM shops
		ORDER BY id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ShopDTO
	for rows.Next() {
		var item ShopDTO
		if err := rows.Scan(&item.ID, &item.Slug, &item.Name, &item.Enabled, &item.OwnerEpoch); err != nil {
			return nil, err
		}
		item.Slug = strings.TrimSpace(item.Slug)
		item.Name = strings.TrimSpace(item.Name)
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *PGService) ListPages(ctx context.Context, shopID, cursor int64, limit int32) ([]PageDTO, int64, error) {
	lim := normalizeLimit(limit)
	rows, err := s.pool.Query(ctx, `
		SELECT id, shop_id, url, COALESCE(name, ''), COALESCE(price_minor, 0), COALESCE(currency, 'USD'),
		       COALESCE(in_stock, false), last_checked_at
		FROM pages
		WHERE ($1 = 0 OR shop_id = $1) AND id > $2
		ORDER BY id ASC
		LIMIT $3
	`, shopID, cursor, lim)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var (
		pages      []PageDTO
		nextCursor int64
	)
	for rows.Next() {
		var p PageDTO
		var checkedAt *time.Time
		if err := rows.Scan(&p.ID, &p.ShopID, &p.URL, &p.Name, &p.PriceMinor, &p.Currency, &p.InStock, &checkedAt); err != nil {
			return nil, 0, err
		}
		p.LastCheckedAt = nullableTime(checkedAt)
		nextCursor = p.ID
		pages = append(pages, p)
	}
	return pages, nextCursor, rows.Err()
}

func (s *PGService) GetPageHistory(ctx context.Context, userID, pageID, cursor int64, limit int32) ([]ObservationDTO, int64, error) {
	lim := normalizeLimit(limit)
	rows, err := s.pool.Query(ctx, `
		SELECT id, page_id, price_minor, currency, in_stock, observed_at
		FROM price_observations
		WHERE page_id = $1 AND id > $2
		  AND EXISTS (
			SELECT 1 FROM watches w WHERE w.page_id = price_observations.page_id AND w.user_id = $4
		  )
		ORDER BY id ASC
		LIMIT $3
	`, pageID, cursor, lim, userID)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var (
		items      []ObservationDTO
		nextCursor int64
	)
	for rows.Next() {
		var obs ObservationDTO
		var observedAt time.Time
		if err := rows.Scan(&obs.ID, &obs.PageID, &obs.PriceMinor, &obs.Currency, &obs.InStock, &observedAt); err != nil {
			return nil, 0, err
		}
		obs.ObservedAt = observedAt.UTC()
		nextCursor = obs.ID
		items = append(items, obs)
	}
	return items, nextCursor, rows.Err()
}

func (s *PGService) CreateWatch(ctx context.Context, userID, pageID int64) (WatchDTO, error) {
	var w WatchDTO
	var page PageDTO
	err := s.pool.QueryRow(ctx, `
		WITH selected_page AS (
			SELECT p.id, p.shop_id, p.url, COALESCE(p.name, ''), COALESCE(p.price_minor, 0),
			       COALESCE(p.currency, s.currency), COALESCE(p.in_stock, false), p.last_checked_at
			FROM pages p JOIN shops s ON s.id = p.shop_id
			WHERE p.id = $2 AND s.enabled = true
		), inserted AS (
			INSERT INTO watches (user_id, page_id)
			SELECT $1, id FROM selected_page
			ON CONFLICT (user_id, page_id) DO UPDATE SET page_id = EXCLUDED.page_id
			RETURNING id, user_id, page_id, created_at
		)
		SELECT i.id, i.user_id, i.page_id, i.created_at,
		       p.id, p.shop_id, p.url, COALESCE(p.name, ''), COALESCE(p.price_minor, 0),
		       COALESCE(p.currency, s.currency), COALESCE(p.in_stock, false), p.last_checked_at
		FROM inserted i JOIN pages p ON p.id = i.page_id JOIN shops s ON s.id = p.shop_id
	`, userID, pageID).Scan(
		&w.ID, &w.UserID, &w.PageID, &w.CreatedAt,
		&page.ID, &page.ShopID, &page.URL, &page.Name, &page.PriceMinor,
		&page.Currency, &page.InStock, &page.LastCheckedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		var exists bool
		if checkErr := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pages WHERE id = $1)`, pageID).Scan(&exists); checkErr == nil && exists {
			return WatchDTO{}, ErrForbidden
		}
		return WatchDTO{}, ErrNotFound
	}
	if err != nil {
		return WatchDTO{}, err
	}
	page.Currency = strings.TrimSpace(page.Currency)
	page.LastCheckedAt = nullableTime(page.LastCheckedAt)
	w.Page = &page
	return w, nil
}

func (s *PGService) CreateWatchByURL(ctx context.Context, userID int64, rawURL string) (WatchDTO, error) {
	rawURL = strings.TrimSpace(rawURL)
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil {
		return WatchDTO{}, ErrBadRequest
	}

	var pageID int64
	err = s.pool.QueryRow(ctx, `SELECT id FROM pages WHERE url = $1`, rawURL).Scan(&pageID)
	if errors.Is(err, pgx.ErrNoRows) {
		var shopID int64
		err = s.pool.QueryRow(ctx, `
			SELECT id FROM shops WHERE enabled = true AND lower(hostname) = lower($1) LIMIT 1
		`, parsed.Hostname()).Scan(&shopID)
		if err != nil {
			return WatchDTO{}, ErrNotFound
		}
		err = s.pool.QueryRow(ctx, `
			INSERT INTO pages (shop_id, url, kind, status, depth, tier, currency)
			SELECT $1, $2, 'product', 'active', 0, 1, currency FROM shops WHERE id = $1
			RETURNING id
		`, shopID, rawURL).Scan(&pageID)
	}
	if err != nil {
		return WatchDTO{}, err
	}
	return s.CreateWatch(ctx, userID, pageID)
}

func (s *PGService) ListWatches(ctx context.Context, userID, cursor int64, limit int32) ([]WatchDTO, int64, error) {
	lim := normalizeLimit(limit)
	rows, err := s.pool.Query(ctx, `
		SELECT w.id, w.user_id, w.page_id, p.url, COALESCE(p.name, ''),
		       COALESCE(p.price_minor, 0), COALESCE(p.currency, 'USD'), COALESCE(p.in_stock, false),
		       w.created_at
		FROM watches w
		JOIN pages p ON p.id = w.page_id
		WHERE w.user_id = $1 AND w.id > $2
		ORDER BY w.id ASC
		LIMIT $3
	`, userID, cursor, lim)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var (
		items      []WatchDTO
		nextCursor int64
	)
	for rows.Next() {
		var w WatchDTO
		var page PageDTO
		if err := rows.Scan(
			&w.ID, &w.UserID, &w.PageID, &page.URL, &page.Name,
			&page.PriceMinor, &page.Currency, &page.InStock, &w.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		page.ID = w.PageID
		page.Currency = strings.TrimSpace(page.Currency)
		w.Page = &page
		nextCursor = w.ID
		items = append(items, w)
	}
	return items, nextCursor, rows.Err()
}

func (s *PGService) DeleteWatch(ctx context.Context, userID, watchID int64) error {
	tag, err := s.pool.Exec(ctx, `
		DELETE FROM watches WHERE id = $1 AND user_id = $2
	`, watchID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PGService) CreateAlert(
	ctx context.Context,
	userID, watchID int64,
	kind string,
	thresholdMinor *int64,
	currency string,
) (AlertDTO, error) {
	var ownerID int64
	err := s.pool.QueryRow(ctx, `SELECT user_id FROM watches WHERE id = $1`, watchID).Scan(&ownerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return AlertDTO{}, ErrNotFound
	}
	if err != nil {
		return AlertDTO{}, err
	}
	if ownerID != userID {
		return AlertDTO{}, ErrForbidden
	}

	normCurrency := strings.ToUpper(strings.TrimSpace(currency))
	if normCurrency == "" {
		normCurrency = "USD"
	}
	if _, err := normalizeCurrency(normCurrency); err != nil {
		return AlertDTO{}, ErrBadRequest
	}

	var a AlertDTO
	err = s.pool.QueryRow(ctx, `
		INSERT INTO alerts (watch_id, kind, threshold_minor, currency, enabled, armed)
		VALUES ($1, $2::alert_kind, $3, $4, true, true)
		RETURNING id, watch_id, kind::text, threshold_minor, currency, enabled, armed, created_at
	`, watchID, kind, thresholdMinor, normCurrency).Scan(
		&a.ID, &a.WatchID, &a.Kind, &a.ThresholdMinor, &a.Currency, &a.Enabled, &a.Armed, &a.CreatedAt,
	)
	if err != nil {
		return AlertDTO{}, err
	}
	return a, nil
}

func (s *PGService) UpdateAlert(
	ctx context.Context,
	userID, alertID int64,
	thresholdMinor *int64,
	currency *string,
	enabled *bool,
	armed *bool,
) (AlertDTO, error) {
	var curr string
	if currency != nil {
		curr = strings.ToUpper(strings.TrimSpace(*currency))
		if _, err := normalizeCurrency(curr); err != nil {
			return AlertDTO{}, ErrBadRequest
		}
	}

	var a AlertDTO
	err := s.pool.QueryRow(ctx, `
		UPDATE alerts a
		SET threshold_minor = COALESCE($3, a.threshold_minor),
		    currency        = COALESCE(NULLIF($4, ''), a.currency),
		    enabled         = COALESCE($5, a.enabled),
		    armed           = COALESCE($6, a.armed)
		FROM watches w
		WHERE a.id = $1 AND w.id = a.watch_id AND w.user_id = $2
		RETURNING a.id, a.watch_id, a.kind::text, a.threshold_minor, a.currency, a.enabled, a.armed, a.created_at
	`, alertID, userID, thresholdMinor, curr, enabled, armed).Scan(
		&a.ID, &a.WatchID, &a.Kind, &a.ThresholdMinor, &a.Currency, &a.Enabled, &a.Armed, &a.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return AlertDTO{}, ErrNotFound
	}
	if err != nil {
		return AlertDTO{}, err
	}
	return a, nil
}

func (s *PGService) DeleteAlert(ctx context.Context, userID, alertID int64) error {
	tag, err := s.pool.Exec(ctx, `
		DELETE FROM alerts a
		USING watches w
		WHERE a.id = $1 AND w.id = a.watch_id AND w.user_id = $2
	`, alertID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PGService) ListAlertEvents(
	ctx context.Context,
	userID, cursor int64,
	limit int32,
) ([]AlertEventDTO, int64, error) {
	lim := normalizeLimit(limit)
	rows, err := s.pool.Query(ctx, `
		SELECT ae.id, ae.alert_id, ae.observation_id, ae.status::text, ae.queued_at, ae.sent_at, ae.created_at
		FROM alert_events ae
		JOIN alerts a ON a.id = ae.alert_id
		JOIN watches w ON w.id = a.watch_id
		WHERE w.user_id = $1 AND ae.id > $2
		ORDER BY ae.id ASC
		LIMIT $3
	`, userID, cursor, lim)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var (
		out        []AlertEventDTO
		nextCursor int64
	)
	for rows.Next() {
		var (
			ev       AlertEventDTO
			queuedAt *time.Time
			sentAt   *time.Time
		)
		if err := rows.Scan(&ev.ID, &ev.AlertID, &ev.ObservationID, &ev.Status, &queuedAt, &sentAt, &ev.CreatedAt); err != nil {
			return nil, 0, err
		}
		ev.QueuedAt = queuedAt
		ev.SentAt = sentAt
		nextCursor = ev.ID
		out = append(out, ev)
	}
	return out, nextCursor, rows.Err()
}

func (s *PGService) ListCrawlHealth(ctx context.Context) ([]ShopHealthDTO, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT s.id,
		       s.adapter_key,
		       COALESCE((SELECT count(*) FROM crawl_attempts ca
		                 WHERE ca.shop_id = s.id AND ca.outcome IN ('error', 'fetch_error')
		                   AND ca.created_at >= now() - interval '24 hours'), 0)::int,
		       COALESCE((SELECT count(*) FROM crawl_attempts ca
		                 WHERE ca.shop_id = s.id AND ca.outcome = 'parse_error'
		                   AND ca.created_at >= now() - interval '24 hours'), 0)::int,
		       s.parser_broken,
		       COALESCE((SELECT ca.error FROM crawl_attempts ca
		                 WHERE ca.shop_id = s.id AND ca.error IS NOT NULL
		                 ORDER BY ca.id DESC LIMIT 1), ''),
		       COALESCE(MAX(p.last_checked_at), s.created_at)
		FROM shops s
		LEFT JOIN pages p ON p.shop_id = s.id
		GROUP BY s.id, s.adapter_key, s.parser_broken, s.created_at
		ORDER BY s.id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ShopHealthDTO
	for rows.Next() {
		var h ShopHealthDTO
		if err := rows.Scan(&h.ShopID, &h.Slug, &h.ConsecutiveErrors, &h.ParseFailures,
			&h.AlertsPaused, &h.LastError, &h.LastCheckedAt); err != nil {
			return nil, err
		}
		h.LastCheckedAt = h.LastCheckedAt.UTC()
		h.LagSeconds = maxInt64(0, int64(time.Since(h.LastCheckedAt).Seconds()))
		out = append(out, h)
	}
	return out, rows.Err()
}

func (s *PGService) CreateShop(ctx context.Context, hostname, adapterKey, currency string, enabled bool, minDelayMS int32) (ShopDTO, error) {
	hostname = strings.ToLower(strings.TrimSpace(hostname))
	adapterKey = strings.TrimSpace(adapterKey)
	if hostname == "" || adapterKey == "" || strings.ContainsAny(hostname, "/:@") {
		return ShopDTO{}, ErrInvalidInput
	}
	normCurrency, err := normalizeCurrency(currency)
	if err != nil {
		return ShopDTO{}, ErrInvalidInput
	}
	if minDelayMS <= 0 {
		minDelayMS = 2000
	}
	var shop ShopDTO
	err = s.pool.QueryRow(ctx, `
		INSERT INTO shops (hostname, adapter_key, currency, enabled, min_delay_ms)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, adapter_key, hostname, enabled, assignment_epoch
	`, hostname, adapterKey, normCurrency, enabled, minDelayMS).Scan(
		&shop.ID, &shop.Slug, &shop.Name, &shop.Enabled, &shop.OwnerEpoch,
	)
	if err != nil {
		if strings.Contains(err.Error(), "23505") {
			return ShopDTO{}, ErrConflict
		}
		return ShopDTO{}, err
	}
	shop.Slug = strings.TrimSpace(shop.Slug)
	shop.Name = strings.TrimSpace(shop.Name)
	return shop, nil
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func (s *PGService) SetShopEnabled(ctx context.Context, shopID int64, enabled bool) (ShopDTO, error) {
	var item ShopDTO
	err := s.pool.QueryRow(ctx, `
		UPDATE shops
		SET enabled = $2
		WHERE id = $1
		RETURNING id, adapter_key, hostname, enabled, assignment_epoch
	`, shopID, enabled).Scan(&item.ID, &item.Slug, &item.Name, &item.Enabled, &item.OwnerEpoch)
	if errors.Is(err, pgx.ErrNoRows) {
		return ShopDTO{}, ErrNotFound
	}
	if err != nil {
		return ShopDTO{}, fmt.Errorf("update shop enabled: %w", err)
	}
	return item, nil
}
