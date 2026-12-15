package conf_test

import (
	"testing"

	adminconf "buy-ticket/api-bgmanage/conf"
	bookingconf "buy-ticket/api-booking/conf"
	scheduleconf "buy-ticket/svc-bg-schedule/conf"
)

func TestStandaloneConfigBuilders(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("APP_ENV", "prod")
	t.Setenv("APP_ROLE", "ignored-by-standalone")
	t.Setenv("APP_REDIS_ADDR", "redis:6379")
	t.Setenv("APP_SERVER_ADDR", ":9080")
	t.Setenv("APP_ADMIN_SERVER_ADDR", ":9082")
	t.Setenv("APP_ORDER_PAYMENT_TTL_MINUTES", "7")
	t.Setenv("APP_PAYMENT_RECONCILE_WORKERS", "2")

	admin, err := adminconf.ConfigBuilder()
	if err != nil {
		t.Fatal(err)
	}
	if admin.HTTP.Addr != ":9082" || admin.Redis.Addr != "redis:6379" {
		t.Fatalf("admin address = %q, Redis address = %q", admin.HTTP.Addr, admin.Redis.Addr)
	}

	booking, err := bookingconf.ConfigBuilder()
	if err != nil {
		t.Fatal(err)
	}
	if booking.HTTP.Addr != ":9080" || booking.Order.PaymentTTLMinutes != 7 {
		t.Fatalf("booking address = %q, payment TTL = %d", booking.HTTP.Addr, booking.Order.PaymentTTLMinutes)
	}

	schedule, err := scheduleconf.ConfigBuilder()
	if err != nil {
		t.Fatal(err)
	}
	if schedule.Order.PaymentTTLMinutes != 7 || schedule.Jobs.PaymentWorkers != 2 {
		t.Fatalf("scheduler payment TTL = %d, payment workers = %d", schedule.Order.PaymentTTLMinutes, schedule.Jobs.PaymentWorkers)
	}
}
