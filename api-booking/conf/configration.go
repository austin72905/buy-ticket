package conf

import (
	_ "embed"
	"errors"
	"time"

	"buy-ticket/api-booking/domain"
	"buy-ticket/internal/bootstrap"
	shared "buy-ticket/internal/conf"
)

//go:embed default.yaml
var defaultConfig []byte

// Config 保存售票 API 所需的設定。
type Config struct {
	shared.BookingConfig `mapstructure:",squash"`
	App                  shared.AppConfig      `mapstructure:"app"`
	Postgres             shared.PostgresConfig `mapstructure:"postgres"`
	Session              shared.SessionConfig  `mapstructure:"session"`
	HTTP                 HTTP                  `mapstructure:"-"`
	ConfigSourceLoaded   string                `mapstructure:"-"`
}

// HTTP 整理售票 API 所需的 HTTP 設定。
type HTTP struct {
	Addr         string
	PprofEnabled bool
	SessionTTL   time.Duration
	Admission    domain.AdmissionPolicy
}

// ConfigBuilder 載入售票 API 的 default.yaml 和環境變數。
func ConfigBuilder() (Config, error) {
	var cfg Config
	source, err := shared.Read(defaultConfig, &cfg)
	if err != nil {
		return Config{}, err
	}
	if cfg.App.ServerAddr == "" {
		return Config{}, errors.New("APP_SERVER_ADDR is required")
	}
	if err := shared.ValidateBackends(cfg.Postgres, cfg.Redis); err != nil {
		return Config{}, err
	}
	cfg.HTTP = HTTPSettings(cfg.App, cfg.Session, cfg.Queue)
	cfg.ConfigSourceLoaded = source
	return cfg, nil
}

// HTTPSettings 將監聽位址、登入期限和排隊限制轉為 HTTP 設定。
func HTTPSettings(app shared.AppConfig, session shared.SessionConfig, queue shared.QueueConfig) HTTP {
	return HTTP{
		Addr:         app.ServerAddr,
		PprofEnabled: app.PprofEnabled,
		SessionTTL:   time.Duration(bootstrap.PositiveInt(session.TTLHours, 168)) * time.Hour,
		Admission: domain.AdmissionPolicy{
			MaxInFlight: max(queue.JoinMaxInFlight, 0),
			RetryAfter:  bootstrap.Seconds(queue.JoinRetryAfterSeconds, 1),
		},
	}
}
