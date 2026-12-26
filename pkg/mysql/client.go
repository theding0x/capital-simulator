// Package mysql wraps database/sql with the conventions used across
// capital-simulator: env-driven DSN, ping-on-connect (retried until the
// server accepts connections or the connect timeout lapses), and a single
// *sql.DB handle that callers receive.
package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"time"

	driver "github.com/go-sql-driver/mysql"
)

// DefaultConnectTimeout bounds how long Connect keeps retrying the initial
// ping. It covers MySQL's first-init on an empty volume, during which the
// image runs a temporary server with networking off and every TCP dial is
// refused (issue #558). Override with MYSQL_CONNECT_TIMEOUT (a Go duration).
const DefaultConnectTimeout = 60 * time.Second

// MaxConnectTimeout caps MYSQL_CONNECT_TIMEOUT so a mistyped value cannot
// turn a missing database into a service that hangs instead of exiting.
const MaxConnectTimeout = 10 * time.Minute

// DefaultMigrateTimeout bounds the start-up migration run. A fresh volume
// applies every migration a service has, which on a busy host outlasts the
// 30 s the services once allowed. Override with MYSQL_MIGRATE_TIMEOUT.
const DefaultMigrateTimeout = 5 * time.Minute

// MaxMigrateTimeout caps MYSQL_MIGRATE_TIMEOUT.
const MaxMigrateTimeout = 30 * time.Minute

const (
	pingBackoffInitial = 250 * time.Millisecond
	pingBackoffMax     = 5 * time.Second
)

// Config holds connection settings for a MySQL client.
type Config struct {
	DSN            string        // e.g. root:capital@tcp(mysql:3306)/commodity?parseTime=true&loc=UTC
	ConnectTimeout time.Duration // default DefaultConnectTimeout
	MigrateTimeout time.Duration // default DefaultMigrateTimeout
	AppName        string        // informational only
}

// ConfigFromEnv reads MYSQL_DSN from the environment. If unset, it builds a
// default DSN pointing at mysql:3306 using the service name as the schema.
func ConfigFromEnv(service string) Config {
	dsn := getenvDefault("MYSQL_DSN",
		fmt.Sprintf("root:capital@tcp(mysql:3306)/%s?parseTime=true&loc=UTC", service))
	timeout := DefaultConnectTimeout
	if v := os.Getenv("MYSQL_CONNECT_TIMEOUT"); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			timeout = min(d, MaxConnectTimeout)
		}
	}
	migrate := DefaultMigrateTimeout
	if v := os.Getenv("MYSQL_MIGRATE_TIMEOUT"); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			migrate = min(d, MaxMigrateTimeout)
		}
	}
	return Config{
		DSN:            dsn,
		ConnectTimeout: timeout,
		MigrateTimeout: migrate,
		AppName:        service,
	}
}

// Validate ensures the config has the minimum required values and a DSN
// the driver can parse with a known network.
func (c Config) Validate() error {
	if c.DSN == "" {
		return errors.New("mysql: DSN is required")
	}
	// Reject a DSN whose network is not one we dial: without this, a DSN
	// missing its '@' reaches the dialer, whose error ("unknown network
	// user:pass") carries the credentials into the logs (issue #563).
	// Neither error below quotes the DSN.
	parsed, err := driver.ParseDSN(c.DSN)
	if err != nil {
		return fmt.Errorf("mysql: invalid DSN: %w", err)
	}
	if !knownNetworks[parsed.Net] {
		return errors.New("mysql: invalid DSN: network must be tcp, tcp4, tcp6 or unix (is the '@' after the credentials missing?)")
	}
	return nil
}

// DB wraps a connected *sql.DB.
type DB struct {
	SQL *sql.DB
}

// Connect opens a *sql.DB using cfg.DSN and pings the server to verify the
// connection is live. A ping that fails before the server answers (refused
// dial, reset, timeout) is retried with capped exponential backoff until
// cfg.ConnectTimeout or ctx expires; a definitive answer from the server,
// such as access denied, fails at once. Callers should defer Close.
func Connect(ctx context.Context, cfg Config) (*DB, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if cfg.ConnectTimeout == 0 {
		cfg.ConnectTimeout = DefaultConnectTimeout
	}

	db, err := sql.Open("mysql", cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("mysql: open: %w", err)
	}

	db.SetConnMaxLifetime(3 * time.Minute)
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)

	pingCtx, cancel := context.WithTimeout(ctx, cfg.ConnectTimeout)
	defer cancel()

	if err := pingWithRetry(pingCtx, db.PingContext, pingBackoffInitial, pingBackoffMax); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("mysql: ping: %w", err)
	}
	return &DB{SQL: db}, nil
}

// pingWithRetry calls ping until it succeeds, the server rejects the client
// outright, or ctx is done. The wait doubles from initial up to maxWait. On
// expiry the returned error wraps both ctx.Err() and the last ping error.
func pingWithRetry(ctx context.Context, ping func(context.Context) error, initial, maxWait time.Duration) error {
	wait := initial
	var lastErr error
	for {
		if ctx.Err() != nil {
			// The backoff timer can win the select against ctx.Done, so the
			// deadline may first be seen here; still report the last ping
			// error.
			return withLastError(ctx.Err(), lastErr)
		}
		err := ping(ctx)
		if err == nil {
			return nil
		}
		var serverErr *driver.MySQLError
		if errors.As(err, &serverErr) {
			return err
		}
		lastErr = err
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return withLastError(ctx.Err(), err)
		case <-timer.C:
		}
		wait = min(wait*2, maxWait)
	}
}

// withLastError wraps ctxErr with the last ping error, unless there is none
// or the ping error already is the context error.
func withLastError(ctxErr, lastErr error) error {
	if lastErr == nil || errors.Is(lastErr, ctxErr) {
		return ctxErr
	}
	return fmt.Errorf("%w (last error: %w)", ctxErr, lastErr)
}

// Close closes the underlying *sql.DB. Safe to call on nil.
func (d *DB) Close() error {
	if d == nil || d.SQL == nil {
		return nil
	}
	return d.SQL.Close()
}

func getenvDefault(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
