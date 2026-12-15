package conf

import (
	_ "embed"
	"errors"
	"time"

	"buy-ticket/internal/bootstrap"
	shared "buy-ticket/internal/conf"
)

//go:embed default.yaml
var defaultConfig []byte

// Config 保存後台 API 所需的設定。
type Config struct {
	App                shared.AppConfig      `mapstructure:"app"`
	Postgres           shared.PostgresConfig `mapstructure:"postgres"`
	Redis              shared.RedisConfig    `mapstructure:"redis"`
	Session            shared.SessionConfig  `mapstructure:"session"`
	HTTP               HTTP                  `mapstructure:"-"`
	ConfigSourceLoaded string                `mapstructure:"-"`
}

// HTTP 整理後台 API 所需的監聽及登入設定。
type HTTP struct {
	Addr         string
	PprofEnabled bool
	SessionTTL   time.Duration
}

// ConfigBuilder 載入後台 API 的 default.yaml 和環境變數。
func ConfigBuilder() (Config, error) {
	var cfg Config
	source, err := shared.Read(defaultConfig, &cfg)
	if err != nil {
		return Config{}, err
	}
	if cfg.App.AdminServerAddr == "" {
		return Config{}, errors.New("APP_ADMIN_SERVER_ADDR is required")
	}
	if err := shared.ValidateBackends(cfg.Postgres, cfg.Redis); err != nil {
		return Config{}, err
	}
	cfg.HTTP = HTTPSettings(cfg.App, cfg.Session)
	cfg.ConfigSourceLoaded = source
	return cfg, nil
}

// HTTPSettings 將後台的監聽位址和登入期限轉為 HTTP 設定。
func HTTPSettings(app shared.AppConfig, session shared.SessionConfig) HTTP {
	return HTTP{
		Addr:         app.AdminServerAddr,
		PprofEnabled: app.PprofEnabled,
		SessionTTL:   time.Duration(bootstrap.PositiveInt(session.TTLHours, 168)) * time.Hour,
	}
}
