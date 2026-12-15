package conf

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestConfigBuilderPrecedence(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("APP_ENV", "")
	t.Setenv("APP_ROLE", "")
	t.Setenv("APP_REDIS_ADDR", "env-redis:6379")
	t.Setenv("REDIS_ADDR", "legacy-redis:6379")
	t.Setenv("APP_ORDER_PAYMENT_TTL_MINUTES", "")
	t.Setenv("ORDER_PAYMENT_TTL_MINUTES", "")
	t.Setenv("APP_POSTGRES_CONN_MAX_IDLE_TIME", "45s")
	if err := os.WriteFile(".env.local", []byte("APP_ENV=dev\nAPP_ROLE=scheduler\nAPP_REDIS_ADDR=dotenv-redis:6379\nAPP_QUEUE_RELEASE_LIMIT=75\nAPP_ORDER_PAYMENT_TTL_MINUTES=3\n"), 0600); err != nil {
		t.Fatal(err)
	}

	cfg, err := ConfigBuilder()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.App.Env != "dev" || cfg.App.Role != "scheduler" || cfg.Order.PaymentTTLMinutes != 3 {
		t.Fatalf("unexpected app configuration: %+v, order config: %+v", cfg.App, cfg.Order)
	}
	if cfg.Redis.Addr != "env-redis:6379" || cfg.Queue.ReleaseLimit != 75 || cfg.Queue.JoinMaxInFlight != 500 {
		t.Fatalf("unexpected merge: redis address %q, queue config %+v", cfg.Redis.Addr, cfg.Queue)
	}
	if cfg.Postgres.ConnMaxIdleTime != 45*time.Second {
		t.Fatalf("idle time = %s, want 45s", cfg.Postgres.ConnMaxIdleTime)
	}

	t.Setenv("APP_REDIS_ADDR", "")
	t.Setenv("APP_POSTGRES_CONN_MAX_IDLE_TIME", "60")
	if err := os.WriteFile(".env", []byte("APP_ROLE=api\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err = ConfigBuilder()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Redis.Addr != "legacy-redis:6379" {
		t.Fatalf("Redis address = %q, want legacy environment override", cfg.Redis.Addr)
	}
	if cfg.App.Role != "api" || cfg.ConfigSourceLoaded != "default.yaml + .env" {
		t.Fatalf("expected existing .env to take precedence, got role %q and source %q", cfg.App.Role, cfg.ConfigSourceLoaded)
	}
	if cfg.Postgres.ConnMaxIdleTime != time.Minute {
		t.Fatalf("idle time = %s, want 1m", cfg.Postgres.ConnMaxIdleTime)
	}
}

func TestConfigBuilderProductionRequiresRedisEnvironment(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("APP_ENV", "prod")
	t.Setenv("APP_REDIS_ADDR", "")
	t.Setenv("REDIS_ADDR", "")
	if err := os.WriteFile(".env.local", []byte("APP_REDIS_ADDR=dotenv-redis:6379\n"), 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := ConfigBuilder(); err == nil || !strings.Contains(err.Error(), "APP_REDIS_ADDR is required") {
		t.Fatalf("ConfigBuilder() error = %v, want missing Redis address", err)
	}
}

func TestConfigBuilderDevUsesSharedYAMLDefaults(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("APP_ENV", "dev")
	t.Setenv("APP_ROLE", "")
	t.Setenv("APP_REDIS_ADDR", "localhost:6379")
	t.Setenv("REDIS_ADDR", "")
	t.Setenv("APP_ORDER_PAYMENT_TTL_MINUTES", "")
	t.Setenv("ORDER_PAYMENT_TTL_MINUTES", "")

	cfg, err := ConfigBuilder()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.App.Env != "dev" || cfg.App.Role != "all" || cfg.Redis.Addr != "localhost:6379" || cfg.ConfigSourceLoaded != "default.yaml" {
		t.Fatalf("unexpected defaults: %+v, Redis address=%q, source=%q", cfg.App, cfg.Redis.Addr, cfg.ConfigSourceLoaded)
	}
	if cfg.Order.PaymentTTLMinutes != 10 {
		t.Fatalf("dev payment TTL = %d, want the shared default of 10", cfg.Order.PaymentTTLMinutes)
	}
}
