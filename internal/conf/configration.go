package conf

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	BookingConfig      `mapstructure:",squash"`
	App                AppConfig      `mapstructure:"app"`
	Session            SessionConfig  `mapstructure:"session"`
	Postgres           PostgresConfig `mapstructure:"postgres"`
	Outbox             OutboxConfig   `mapstructure:"outbox"`
	ConfigSourceLoaded string         `mapstructure:"-"`
}

// BookingConfig 是售票交易和背景排程都需要的設定。
type BookingConfig struct {
	Queue   QueueConfig   `mapstructure:"queue"`
	Order   OrderConfig   `mapstructure:"order"`
	Redis   RedisConfig   `mapstructure:"redis"`
	Payment PaymentConfig `mapstructure:"payment"`
}

type AppConfig struct {
	Env             string `mapstructure:"env"`
	Role            string `mapstructure:"role"`
	ServerAddr      string `mapstructure:"server_addr"`
	AdminServerAddr string `mapstructure:"admin_server_addr"`
	PprofEnabled    bool   `mapstructure:"pprof_enabled"`
}

type QueueConfig struct {
	ReleaseLimit          int `mapstructure:"release_limit"`
	JoinMaxInFlight       int `mapstructure:"join_max_in_flight"`
	JoinRetryAfterSeconds int `mapstructure:"join_retry_after_seconds"`
}

type OrderConfig struct {
	ExpireBatchSize   int `mapstructure:"expire_batch_size"`
	PaymentTTLMinutes int `mapstructure:"payment_ttl_minutes"`
}

type SessionConfig struct {
	TTLHours int `mapstructure:"ttl_hours"`
}

type PostgresConfig struct {
	DSN             string        `mapstructure:"dsn"`
	MaxIdleConns    int           `mapstructure:"pool_max_idle_conns"`
	MaxOpenConns    int           `mapstructure:"pool_max_open_conns"`
	ConnMaxIdleTime time.Duration `mapstructure:"conn_max_idle_time"`
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`
}

type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	DB       int    `mapstructure:"db"`
	Password string `mapstructure:"password"`
}

type PaymentConfig struct {
	Mock      PaymentMockConfig           `mapstructure:"mock"`
	Breaker   servicePaymentBreakerConfig `mapstructure:"breaker"`
	Reconcile PaymentReconcileConfig      `mapstructure:"reconcile"`
}

type PaymentMockConfig struct {
	MerchantID     string `mapstructure:"merchant_id"`
	HashKey        string `mapstructure:"hash_key"`
	HashIV         string `mapstructure:"hash_iv"`
	BaseURL        string `mapstructure:"base_url"`
	BackupBaseURL  string `mapstructure:"backup_base_url"`
	CallbackURL    string `mapstructure:"callback_url"`
	TimeoutSeconds int    `mapstructure:"timeout_seconds"`
}

type servicePaymentBreakerConfig struct {
	Enabled             bool   `mapstructure:"enabled"`
	ConsecutiveFailures uint32 `mapstructure:"consecutive_failures"`
	OpenTimeoutSeconds  int    `mapstructure:"open_timeout_seconds"`
	HalfOpenMaxRequests uint32 `mapstructure:"half_open_max_requests"`
}

type PaymentReconcileConfig struct {
	Enabled           bool `mapstructure:"enabled"`
	BatchSize         int  `mapstructure:"batch_size"`
	Workers           int  `mapstructure:"workers"`
	DelaySeconds      int  `mapstructure:"delay_seconds"`
	RetryAfterSeconds int  `mapstructure:"retry_after_seconds"`
	MaxAttempts       int  `mapstructure:"max_attempts"`
}

type OutboxConfig struct {
	Publish OutboxPublishConfig `mapstructure:"publish"`
}

type OutboxPublishConfig struct {
	Enabled           bool `mapstructure:"enabled"`
	BatchSize         int  `mapstructure:"batch_size"`
	RetryAfterSeconds int  `mapstructure:"retry_after_seconds"`
}

//go:embed default.yaml
var defaultConfig []byte

// ConfigBuilder 讀取根目錄整合入口所需的設定。
func ConfigBuilder() (Config, error) {
	var cfg Config
	source, err := Read(defaultConfig, &cfg)
	if err != nil {
		return Config{}, err
	}
	cfg.ConfigSourceLoaded = source
	if err := validate(cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Read 將指定的 YAML 預設值和環境覆蓋讀入服務自己的設定結構。
func Read(defaults []byte, config any) (string, error) {

	// 使用viper 讀取default.yaml
	v := viper.New()
	v.SetConfigType("yaml")
	if err := v.ReadConfig(bytes.NewReader(defaults)); err != nil {
		return "", fmt.Errorf("read default.yaml: %w", err)
	}

	keys := v.AllKeys()
	for _, key := range keys {
		if err := v.BindEnv(append([]string{key}, envNames(key)...)...); err != nil {
			return "", fmt.Errorf("bind %s: %w", key, err)
		}
	}

	var local *viper.Viper
	env := strings.TrimSpace(v.GetString("app.env"))
	if env == "local" || env == "dev" {
		for _, path := range []string{".env", ".env.local"} {
			candidate := viper.New()
			candidate.SetConfigFile(path)
			candidate.SetConfigType("dotenv")
			if err := candidate.ReadInConfig(); err != nil {
				if errors.Is(err, fs.ErrNotExist) {
					continue
				}
				return "", fmt.Errorf("read %s: %w", path, err)
			}
			local = candidate
			break
		}
	}

	source := "default.yaml"
	if local != nil {
		overrides := viper.New()
		for _, key := range keys {
			for _, name := range envNames(key) {
				if value := strings.TrimSpace(local.GetString(name)); value != "" {
					overrides.Set(key, value)
					break
				}
			}
		}
		if err := v.MergeConfigMap(overrides.AllSettings()); err != nil {
			return "", fmt.Errorf("apply %s: %w", local.ConfigFileUsed(), err)
		}
		source += " + " + local.ConfigFileUsed()
	}

	if err := v.UnmarshalExact(config, viper.DecodeHook(decodeConfigValue)); err != nil {
		return "", fmt.Errorf("decode configuration: %w", err)
	}
	return source, nil
}

func decodeConfigValue(from, to reflect.Type, value any) (any, error) {
	if from.Kind() != reflect.String {
		return value, nil
	}
	raw := strings.TrimSpace(value.(string))
	if to != reflect.TypeFor[time.Duration]() {
		return raw, nil
	}
	if seconds, err := strconv.ParseInt(raw, 10, 64); err == nil && seconds > 0 {
		return time.ParseDuration(raw + "s")
	}
	return time.ParseDuration(raw)
}

func envNames(key string) []string {
	name := strings.ToUpper(strings.ReplaceAll(strings.TrimPrefix(key, "app."), ".", "_"))
	switch key {
	case "app.env", "app.role":
		return []string{"APP_" + name}
	default:
		return []string{"APP_" + name, name}
	}
}

func validate(cfg Config) error {
	switch cfg.App.Role {
	case "all", "api", "scheduler":
	default:
		return fmt.Errorf("unsupported APP_ROLE %q", cfg.App.Role)
	}
	if cfg.App.ServerAddr == "" {
		return errors.New("APP_SERVER_ADDR is required")
	}
	return ValidateBackends(cfg.Postgres, cfg.Redis)
}

// ValidateBackends 檢查 PostgreSQL 和 Redis 是否有連線設定。
func ValidateBackends(postgres PostgresConfig, redis RedisConfig) error {
	switch {
	case postgres.DSN == "":
		return errors.New("APP_POSTGRES_DSN is required")
	case redis.Addr == "":
		return errors.New("APP_REDIS_ADDR is required")
	}
	return nil
}
