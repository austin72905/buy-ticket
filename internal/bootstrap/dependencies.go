package bootstrap

import (
	"time"

	bookingrepo "buy-ticket/api-booking/repository"
	db "buy-ticket/db/sqlc"
	bookingcore "buy-ticket/internal/booking"
	"buy-ticket/internal/conf"
	"buy-ticket/internal/eventcache"
	"buy-ticket/internal/repository"
	"buy-ticket/internal/session"

	infraapp "github.com/austin72905/go-infra/app"
	infrapostgres "github.com/austin72905/go-infra/postgres"
	infraredis "github.com/austin72905/go-infra/redis"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Postgres 註冊並設定目前程序的資料庫連線池。
func Postgres(runtime *infraapp.Runtime, cfg conf.PostgresConfig) *pgxpool.Pool {
	pg := infrapostgres.Register(runtime, "main")
	pg.SetDSN(cfg.DSN)
	pg.SetPoolSize(cfg.MaxIdleConns, cfg.MaxOpenConns)
	pg.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)
	pg.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	return pg.Pool()
}

func redis(runtime *infraapp.Runtime, name string, cfg conf.RedisConfig) *infraredis.Component {
	component := infraredis.Register(runtime, name)
	component.SetAddr(cfg.Addr)
	component.SetDB(cfg.DB)
	component.SetPassword(cfg.Password)
	return component
}

// Sessions 建立以 Redis 儲存的登入 session。
func Sessions(runtime *infraapp.Runtime, cfg conf.RedisConfig) session.SessionStore {
	return session.NewRedisSessionStore(redis(runtime, "session", cfg).Client())
}

// EventCache 建立前後台與排程共用的活動快取。
func EventCache(runtime *infraapp.Runtime, cfg conf.RedisConfig) *eventcache.Cache {
	return eventcache.New(redis(runtime, "event-cache", cfg).Client().Raw())
}

// Booking 建立售票與排程共用的訂單交易服務。
func Booking(runtime *infraapp.Runtime, cfg conf.BookingConfig, pool *pgxpool.Pool) *bookingcore.BookingService {
	queries := db.New(pool)
	booking := bookingcore.NewBookingService(
		repository.NewPostgresEventRepository(queries),
		repository.NewPostgresSectionRepository(queries),
		repository.NewPostgresReservationRepository(queries),
		repository.NewPostgresOrderRepository(queries),
		repository.NewPostgresPaymentRepository(queries),
		repository.NewPostgresPaymentAttemptRepository(queries),
		repository.NewPostgresOutboxEventRepository(queries),
		bookingrepo.NewPostgresIdempotencyRepository(queries),
	)
	booking.DB = pool
	booking.EventCache = EventCache(runtime, cfg.Redis)
	booking.OrderPaymentTTL = time.Duration(PositiveInt(cfg.Order.PaymentTTLMinutes, 10)) * time.Minute
	booking.MockPaymentCallbackURL = cfg.Payment.Mock.CallbackURL
	booking.QueueStore = bookingcore.NewRedisQueueStore(redis(runtime, "queue", cfg.Redis).Client(), PositiveInt(cfg.Queue.ReleaseLimit, 1))
	booking.StockStore = bookingcore.NewRedisStockStore(redis(runtime, "stock", cfg.Redis).Client())
	booking.MockPaymentSignature = bookingcore.MockPaymentSignatureConfig{
		MerchantID: cfg.Payment.Mock.MerchantID,
		HashKey:    cfg.Payment.Mock.HashKey,
		HashIV:     cfg.Payment.Mock.HashIV,
	}
	if router := mockPaymentRouter(cfg.Payment); router != nil {
		booking.MockPaymentRouter = router
		booking.MockPaymentClient = router.PrimaryClient()
	}
	return booking
}

func mockPaymentRouter(cfg conf.PaymentConfig) *bookingcore.MockPaymentProviderRouter {
	timeout := Seconds(cfg.Mock.TimeoutSeconds, 3)
	breaker := cfg.Breaker
	settings := bookingcore.PaymentCircuitBreakerConfig{
		Enabled:             breaker.Enabled,
		ConsecutiveFailures: positiveUint32(breaker.ConsecutiveFailures, 5),
		OpenTimeout:         Seconds(breaker.OpenTimeoutSeconds, 30),
		HalfOpenMaxRequests: positiveUint32(breaker.HalfOpenMaxRequests, 1),
	}
	providers := make([]bookingcore.MockPaymentProvider, 0, 2)
	for _, endpoint := range []struct{ name, url string }{
		{"mock_ecpay_primary", cfg.Mock.BaseURL},
		{"mock_ecpay_backup", cfg.Mock.BackupBaseURL},
	} {
		if endpoint.url != "" {
			providers = append(providers, bookingcore.MockPaymentProvider{
				Name: endpoint.name,
				Client: bookingcore.NewCircuitBreakerMockPaymentClient(
					bookingcore.NewHTTPMockPaymentClient(endpoint.url, timeout), settings),
			})
		}
	}
	if len(providers) == 0 {
		return nil
	}
	return bookingcore.NewMockPaymentProviderRouter(providers)
}

// Seconds 將設定的秒數轉換為時間長度。
func Seconds(value, fallback int) time.Duration {
	return time.Duration(PositiveInt(value, fallback)) * time.Second
}

// PositiveInt 在設定值不為正數時使用預設值。
func PositiveInt(value, fallback int) int {
	if value <= 0 {
		return fallback
	}
	return value
}

func positiveUint32(value, fallback uint32) uint32 {
	if value == 0 {
		return fallback
	}
	return value
}
