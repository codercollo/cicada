package main

import (
	"context"
	"errors"
	"flag"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/codercollo/cicada/internal/adapter"
	"github.com/codercollo/cicada/internal/adapter/shopa"
	"github.com/codercollo/cicada/internal/api"
	"github.com/codercollo/cicada/internal/auth"
	"github.com/codercollo/cicada/internal/cluster"
	"github.com/codercollo/cicada/internal/config"
	"github.com/codercollo/cicada/internal/crawler"
	"github.com/codercollo/cicada/internal/db"
	"github.com/codercollo/cicada/internal/fetch"
	"github.com/codercollo/cicada/internal/frontier"
	"github.com/codercollo/cicada/internal/telemetry"
	"github.com/codercollo/cicada/internal/worker"
	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
)

type pgQueue struct {
	pool *pgxpool.Pool
}

type pgOutboxStore struct {
	pool *pgxpool.Pool
}

func (s *pgOutboxStore) ClaimPendingOutboxEvents(ctx context.Context, limit int32) ([]worker.OutboxEvent, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT ae.id, ae.alert_id, ae.observation_id, u.email,
		       COALESCE(p.name, ''), p.url, a.kind::text,
		       COALESCE(o.price_minor, 0), o.currency, o.in_stock
		FROM alert_events ae
		JOIN alerts a ON a.id = ae.alert_id
		JOIN watches w ON w.id = a.watch_id
		JOIN users u ON u.id = w.user_id
		JOIN pages p ON p.id = w.page_id
		JOIN price_observations o ON o.id = ae.observation_id
		WHERE ae.status = 'pending'
		ORDER BY ae.created_at ASC, ae.id ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var events []worker.OutboxEvent
	for rows.Next() {
		var ev worker.OutboxEvent
		if err := rows.Scan(&ev.ID, &ev.AlertID, &ev.ObservationID, &ev.RecipientEmail,
			&ev.PageName, &ev.PageURL, &ev.AlertKind, &ev.PriceMinor, &ev.Currency, &ev.InStock); err != nil {
			return nil, err
		}
		events = append(events, ev)
	}
	return events, rows.Err()
}

func (s *pgOutboxStore) MarkOutboxQueued(ctx context.Context, eventID int64) error {
	_, err := s.pool.Exec(ctx, `UPDATE alert_events SET status = 'queued', queued_at = now() WHERE id = $1 AND status = 'pending'`, eventID)
	return err
}

func (s *pgOutboxStore) MarkOutboxFailed(ctx context.Context, eventID int64) error {
	_, err := s.pool.Exec(ctx, `UPDATE alert_events SET status = 'failed' WHERE id = $1 AND status = 'pending'`, eventID)
	return err
}

func (q *pgQueue) DueCounts(ctx context.Context, shopID int64, now time.Time) (map[int16]int, error) {
	rows, err := q.pool.Query(ctx, `
		SELECT tier, count(*)::int
		FROM pages
		WHERE shop_id = $1 AND status = 'active' AND next_check_at <= $2
		GROUP BY tier
	`, shopID, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := make(map[int16]int)
	for rows.Next() {
		var tier int16
		var n int
		if err := rows.Scan(&tier, &n); err != nil {
			return nil, err
		}
		counts[tier] = n
	}
	return counts, rows.Err()
}

func (q *pgQueue) PickNextDuePage(ctx context.Context, shopID int64, tier int16, now time.Time) (db.PageRecord, error) {
	var rec db.PageRecord
	err := q.pool.QueryRow(ctx, `
		SELECT id, shop_id, url, kind::text, status::text, parent_id, depth, tier,
		       name, price_minor, currency, in_stock, content_hash, suspect_hash,
		       etag, last_modified, fail_count, next_check_at
		FROM pages
		WHERE shop_id = $1 AND tier = $2 AND status = 'active' AND next_check_at <= $3
		ORDER BY next_check_at ASC, id ASC
		LIMIT 1
	`, shopID, tier, now).Scan(
		&rec.ID, &rec.ShopID, &rec.URL, &rec.Kind, &rec.Status, &rec.ParentID,
		&rec.Depth, &rec.Tier, &rec.Name, &rec.PriceMinor, &rec.Currency,
		&rec.InStock, &rec.ContentHash, &rec.SuspectHash, &rec.ETag,
		&rec.LastModified, &rec.FailCount, &rec.NextCheckAt,
	)
	return rec, err
}

func main() {
	envPath := flag.String("env", "app.env", "path to env file (optional)")
	shopID := flag.Int64("shop-id", 1, "shop id to crawl in M1 static mode")
	epoch := flag.Int64("epoch", 0, "ownership epoch")
	httpAddr := flag.String("http-addr", ":8080", "HTTP API listen address")
	clusterAddr := flag.String("cluster-addr", ":9090", "cluster HTTP listen address")
	tokenKey := flag.String("token-key", "", "32-byte symmetric key for PASETO (or TOKEN_SYMMETRIC_KEY)")
	flag.Parse()

	log := zerolog.New(os.Stdout).With().Timestamp().Logger()

	cfgPath := *envPath
	if _, err := os.Stat(cfgPath); err != nil {
		cfgPath = ""
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		log.Fatal().Err(err).Msg("load config")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, cfg.DBDSN)
	if err != nil {
		log.Fatal().Err(err).Msg("connect postgres")
	}
	defer pool.Close()

	store := db.NewStore(pool)
	queue := &pgQueue{pool: pool}

	guard := fetch.NewGuardWithOptions(
		[]string{shopa.Hostname, "shopa.example"},
		cfg.CrawlerMaxURLLen,
		cfg.CrawlerAllowPrivateIP,
		cfg.CrawlerAllowHTTP,
	)
	fetcher := fetch.NewFetcher(guard, cfg.CrawlerUserAgent, cfg.CrawlerConnectTimeout, cfg.CrawlerFetchTimeout, cfg.CrawlerMaxBodyBytes)

	reg := adapter.NewRegistry()
	_ = reg.Register(shopa.New())

	metrics := telemetry.NewMetrics()

	var httpSrv *http.Server
	if cfg.Role == "all" || cfg.Role == "api" {
		key := *tokenKey
		if key == "" {
			key = os.Getenv("TOKEN_SYMMETRIC_KEY")
		}
		if key == "" {
			key = "0123456789abcdef0123456789abcdef" // local dev fallback only
		}

		maker, err := auth.NewTokenMaker(key)
		if err != nil {
			log.Fatal().Err(err).Msg("init token maker")
		}

		distributor := worker.NewRedisTaskDistributor(asynq.RedisClientOpt{Addr: cfg.RedisAddr})
		go func() {
			relay := worker.NewOutboxRelay(&pgOutboxStore{pool: pool}, distributor, 50, 2*time.Second)
			if err := relay.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
				log.Error().Err(err).Msg("outbox relay exited")
			}
		}()
		service := api.NewPGService(pool, store, maker)
		apiSrv, err := api.NewServer(maker, distributor, service)
		if err != nil {
			log.Fatal().Err(err).Msg("init api server")
		}

		mux := http.NewServeMux()
		mux.Handle("/metrics", metrics.Handler())
		mux.Handle("/", apiSrv.Handler())

		httpSrv = &http.Server{
			Addr:              *httpAddr,
			Handler:           mux,
			ReadHeaderTimeout: 5 * time.Second,
		}
		go func() {
			log.Info().Str("addr", *httpAddr).Msg("starting http api server")
			if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				log.Error().Err(err).Msg("http api server error")
			}
		}()
	}

	var clusterSrv *http.Server
	if cfg.Role == "all" || cfg.Role == "cluster" {
		nodeID := "node-1"
		if host, err := os.Hostname(); err == nil && host != "" {
			nodeID = host
		}
		fsm := cluster.NewFSM()
		raftNode := cluster.NewRaftNode(nodeID, fsm)
		raftNode.Campaign()
		coord := cluster.NewCoordinator(nodeID, cluster.NewHashRing(128), cluster.NewMembership(), raftNode)
		coord.JoinNode(nodeID, *clusterAddr, *clusterAddr, time.Now().UTC())

		clusterSrv = &http.Server{
			Addr:              *clusterAddr,
			Handler:           cluster.NewServer(coord).Handler(),
			ReadHeaderTimeout: 5 * time.Second,
		}
		go func() {
			log.Info().Str("addr", *clusterAddr).Str("node_id", nodeID).Msg("starting cluster server")
			if err := clusterSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				log.Error().Err(err).Msg("cluster server error")
			}
		}()
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if httpSrv != nil {
			_ = httpSrv.Shutdown(shutdownCtx)
		}
		if clusterSrv != nil {
			_ = clusterSrv.Shutdown(shutdownCtx)
		}
	}()

	selector := frontier.NewSelector(nil)
	runner := crawler.NewRunner(store, queue, fetcher, reg, selector, crawler.Config{
		LeaseDuration: cfg.CrawlerSlotLease,
		Tier1Interval: cfg.Tier1Interval,
		Tier2Interval: cfg.Tier2Interval,
		Tier3Interval: cfg.Tier3Interval,
	}, log)

	ownership := frontier.NewStaticOwnership([]frontier.Assignment{{ShopID: *shopID, Epoch: *epoch}})
	log.Info().Str("role", cfg.Role).Int64("shop_id", *shopID).Msg("starting cicada")
	if err := runner.Run(ctx, ownership); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal().Err(err).Msg("runner exited with error")
	}
}
