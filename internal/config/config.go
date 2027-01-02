package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	AppEnv    string
	Role      string
	HTTPAddr  string
	GRPCAddr  string
	DBDSN     string
	RedisAddr string

	CrawlerUserAgent      string
	CrawlerConnectTimeout time.Duration
	CrawlerFetchTimeout   time.Duration
	CrawlerMaxBodyBytes   int64
	CrawlerSlotLease      time.Duration
	CrawlerMaxURLLen      int
	CrawlerMaxDepth       int
	CrawlerAllowPrivateIP bool
	CrawlerAllowHTTP      bool

	Tier1Interval time.Duration
	Tier2Interval time.Duration
	Tier3Interval time.Duration
}

func Load(path string) (Config, error) {
	v := viper.New()
	v.SetConfigType("env")
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	v.SetDefault("APP_ENV", "development")
	v.SetDefault("ROLE", "all")
	v.SetDefault("HTTP_ADDR", ":8080")
	v.SetDefault("GRPC_ADDR", ":9090")
	v.SetDefault("REDIS_ADDR", "localhost:6379")
	v.SetDefault("CRAWLER_USER_AGENT", "CicadaBot/0.1 (+mailto:ops@example.com)")
	v.SetDefault("CRAWLER_CONNECT_TIMEOUT", 3*time.Second)
	v.SetDefault("CRAWLER_FETCH_TIMEOUT", 10*time.Second)
	v.SetDefault("CRAWLER_MAX_BODY_BYTES", int64(2<<20))
	v.SetDefault("CRAWLER_SLOT_LEASE", 15*time.Second)
	v.SetDefault("CRAWLER_MAX_URL_LEN", 2048)
	v.SetDefault("CRAWLER_MAX_DEPTH", 3)
	v.SetDefault("TIER1_INTERVAL", 30*time.Minute)
	v.SetDefault("TIER2_INTERVAL", 2*time.Hour)
	v.SetDefault("TIER3_INTERVAL", 12*time.Hour)

	if path != "" {
		v.SetConfigFile(path)
		if err := v.ReadInConfig(); err != nil {
			return Config{}, fmt.Errorf("read config %s: %w", path, err)
		}
	}

	cfg := Config{
		AppEnv:                v.GetString("APP_ENV"),
		Role:                  v.GetString("ROLE"),
		HTTPAddr:              v.GetString("HTTP_ADDR"),
		GRPCAddr:              v.GetString("GRPC_ADDR"),
		DBDSN:                 v.GetString("DB_DSN"),
		RedisAddr:             v.GetString("REDIS_ADDR"),
		CrawlerUserAgent:      v.GetString("CRAWLER_USER_AGENT"),
		CrawlerConnectTimeout: v.GetDuration("CRAWLER_CONNECT_TIMEOUT"),
		CrawlerFetchTimeout:   v.GetDuration("CRAWLER_FETCH_TIMEOUT"),
		CrawlerMaxBodyBytes:   v.GetInt64("CRAWLER_MAX_BODY_BYTES"),
		CrawlerSlotLease:      v.GetDuration("CRAWLER_SLOT_LEASE"),
		CrawlerMaxURLLen:      v.GetInt("CRAWLER_MAX_URL_LEN"),
		CrawlerMaxDepth:       v.GetInt("CRAWLER_MAX_DEPTH"),
		CrawlerAllowPrivateIP: v.GetBool("CRAWLER_ALLOW_PRIVATE_IPS"),
		CrawlerAllowHTTP:      v.GetBool("CRAWLER_ALLOW_HTTP"),
		Tier1Interval:         v.GetDuration("TIER1_INTERVAL"),
		Tier2Interval:         v.GetDuration("TIER2_INTERVAL"),
		Tier3Interval:         v.GetDuration("TIER3_INTERVAL"),
	}

	if cfg.DBDSN == "" {
		return Config{}, fmt.Errorf("DB_DSN is required")
	}
	if cfg.CrawlerFetchTimeout >= cfg.CrawlerSlotLease {
		return Config{}, fmt.Errorf("CRAWLER_FETCH_TIMEOUT must be shorter than CRAWLER_SLOT_LEASE")
	}
	return cfg, nil
}
