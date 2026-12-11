package mysql

import (
	"context"
	"errors"
	"syscall"
	"testing"
	"time"

	driver "github.com/go-sql-driver/mysql"
)

// refused stands in for the dial error a domain service sees while MySQL's
// first-init temporary server runs with networking off (issue #558).
var refused = syscall.ECONNREFUSED

func TestPingWithRetry_SucceedsAfterTransientRefusals(t *testing.T) {
	t.Parallel()
	calls := 0
	ping := func(context.Context) error {
		calls++
		if calls < 4 {
			return refused
		}
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := pingWithRetry(ctx, ping, time.Millisecond, 4*time.Millisecond); err != nil {
		t.Fatalf("pingWithRetry: %v, want nil after the server comes up", err)
	}
	if calls != 4 {
		t.Fatalf("ping calls = %d, want 4", calls)
	}
}

func TestPingWithRetry_GivesUpAtDeadlineWithLastError(t *testing.T) {
	t.Parallel()
	ping := func(context.Context) error { return refused }
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()

	err := pingWithRetry(ctx, ping, time.Millisecond, 5*time.Millisecond)
	if err == nil {
		t.Fatal("pingWithRetry: nil, want an error once the deadline passes")
	}
	if !errors.Is(err, refused) {
		t.Fatalf("err = %v, want it to wrap the last ping error", err)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want it to wrap context.DeadlineExceeded", err)
	}
}

func TestPingWithRetry_ServerRejectionIsNotRetried(t *testing.T) {
	t.Parallel()
	calls := 0
	denied := &driver.MySQLError{Number: 1045, Message: "Access denied"}
	ping := func(context.Context) error {
		calls++
		return denied
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	err := pingWithRetry(ctx, ping, time.Millisecond, time.Millisecond)
	if !errors.Is(err, denied) {
		t.Fatalf("err = %v, want the server's rejection", err)
	}
	if calls != 1 {
		t.Fatalf("ping calls = %d, want 1: a definitive server answer must fail fast", calls)
	}
}

func TestPingWithRetry_RespectsCancelledContext(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls := 0
	ping := func(context.Context) error { calls++; return refused }

	err := pingWithRetry(ctx, ping, time.Millisecond, time.Millisecond)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if calls > 1 {
		t.Fatalf("ping calls = %d, want at most 1 on a cancelled context", calls)
	}
}

func TestConnect_UnreachableServerFailsWithinTimeout(t *testing.T) {
	t.Parallel()
	cfg := Config{DSN: "root:capital@tcp(127.0.0.1:1)/commodity", ConnectTimeout: 200 * time.Millisecond}
	start := time.Now()
	_, err := Connect(context.Background(), cfg)
	if err == nil {
		t.Fatal("Connect: nil error against a closed port")
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("Connect took %v, want it bounded by ConnectTimeout", elapsed)
	}
}

// Not parallel: t.Setenv forbids it.
func TestConfigFromEnv_ConnectTimeout(t *testing.T) {
	t.Setenv("MYSQL_CONNECT_TIMEOUT", "")
	if got := ConfigFromEnv("commodity").ConnectTimeout; got != DefaultConnectTimeout {
		t.Fatalf("default ConnectTimeout = %v, want %v", got, DefaultConnectTimeout)
	}
	t.Setenv("MYSQL_CONNECT_TIMEOUT", "5s")
	if got := ConfigFromEnv("commodity").ConnectTimeout; got != 5*time.Second {
		t.Fatalf("ConnectTimeout = %v, want 5s from MYSQL_CONNECT_TIMEOUT", got)
	}
	t.Setenv("MYSQL_CONNECT_TIMEOUT", "100000h")
	if got := ConfigFromEnv("commodity").ConnectTimeout; got != MaxConnectTimeout {
		t.Fatalf("ConnectTimeout = %v, want it clamped to %v", got, MaxConnectTimeout)
	}
	t.Setenv("MYSQL_CONNECT_TIMEOUT", "not-a-duration")
	if got := ConfigFromEnv("commodity").ConnectTimeout; got != DefaultConnectTimeout {
		t.Fatalf("ConnectTimeout = %v, want default on an unparsable value", got)
	}
}

// When the backoff timer and the context end together, select may pick the
// timer; the next loop must still report the last ping error, not a bare
// context error (CI flake on #566). Cancelling inside ping with a zero
// backoff makes both select cases ready, so each run picks one at random.
func TestPingWithRetry_KeepsLastErrorWhenTimerWinsTheRace(t *testing.T) {
	t.Parallel()
	for i := 0; i < 200; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		ping := func(context.Context) error {
			cancel()
			return refused
		}
		err := pingWithRetry(ctx, ping, 0, 0)
		cancel()
		if !errors.Is(err, refused) || !errors.Is(err, context.Canceled) {
			t.Fatalf("run %d: err = %v, want it to wrap both context.Canceled and the last ping error", i, err)
		}
	}
}
