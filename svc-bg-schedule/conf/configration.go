package conf

import (
	_ "embed"
	"time"

	"buy-ticket/internal/bootstrap"
	shared "buy-ticket/internal/conf"
)

//go:embed default.yaml
var defaultConfig []byte

// Config 保存背景排程所需的設定。
type Config struct {
	shared.BookingConfig `mapstructure:",squash"`
	App                  shared.AppConfig      `mapstructure:"app"`
	Postgres             shared.PostgresConfig `mapstructure:"postgres"`
	Outbox               shared.OutboxConfig   `mapstructure:"outbox"`
	Jobs                 Jobs                  `mapstructure:"-"`
	ConfigSourceLoaded   string                `mapstructure:"-"`
}

// Jobs 保存排程執行的批次、並行與重試設定。
type Jobs struct {
	OrderExpireLimit   int
	PaymentEnabled     bool
	PaymentDelay       time.Duration
	PaymentRetryAfter  time.Duration
	PaymentLimit       int
	PaymentWorkers     int
	PaymentMaxAttempts int
	OutboxEnabled      bool
	OutboxLimit        int
	OutboxRetryAfter   time.Duration
}

// ConfigBuilder 載入背景排程的 default.yaml 和環境變數。
func ConfigBuilder() (Config, error) {
	var cfg Config
	source, err := shared.Read(defaultConfig, &cfg)
	if err != nil {
		return Config{}, err
	}
	if err := shared.ValidateBackends(cfg.Postgres, cfg.Redis); err != nil {
		return Config{}, err
	}
	cfg.Jobs = JobSettings(cfg.Order, cfg.Payment.Reconcile, cfg.Outbox.Publish)
	cfg.ConfigSourceLoaded = source
	return cfg, nil
}

// JobSettings 將批次大小、重試間隔等設定轉為背景工作參數。
func JobSettings(order shared.OrderConfig, payment shared.PaymentReconcileConfig, outbox shared.OutboxPublishConfig) Jobs {
	return Jobs{
		OrderExpireLimit:   bootstrap.PositiveInt(order.ExpireBatchSize, 100),
		PaymentEnabled:     payment.Enabled,
		PaymentDelay:       bootstrap.Seconds(payment.DelaySeconds, 120),
		PaymentRetryAfter:  bootstrap.Seconds(payment.RetryAfterSeconds, 30),
		PaymentLimit:       bootstrap.PositiveInt(payment.BatchSize, 100),
		PaymentWorkers:     bootstrap.PositiveInt(payment.Workers, 5),
		PaymentMaxAttempts: bootstrap.PositiveInt(payment.MaxAttempts, 5),
		OutboxEnabled:      outbox.Enabled,
		OutboxLimit:        bootstrap.PositiveInt(outbox.BatchSize, 100),
		OutboxRetryAfter:   bootstrap.Seconds(outbox.RetryAfterSeconds, 30),
	}
}
