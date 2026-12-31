package main

import (
	"context"
	"errors"
	"flag"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/codercollo/cicada/internal/adapter"
	"github.com/codercollo/cicada/internal/adapter/shopa"
	"github.com/codercollo/cicada/internal/config"
	"github.com/codercollo/cicada/internal/crawler"
	"github.com/codercollo/cicada/internal/db"
	"github.com/codercollo/cicada/internal/fetch"
	"github.com/codercollo/cicada/internal/frontier"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
)

type pgQueue struct {
	pool *pgxpool.Pool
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

	guard := fetch.NewGuard([]string{shopa.Hostname}, cfg.CrawlerMaxURLLen)
	fetcher := fetch.NewFetcher(guard, cfg.CrawlerUserAgent, cfg.CrawlerConnectTimeout, cfg.CrawlerFetchTimeout, cfg.CrawlerMaxBodyBytes)

	reg := adapter.NewRegistry()
	_ = reg.Register(shopa.New())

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
