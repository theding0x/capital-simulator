package mysql

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"os/signal"
	"syscall"
	"time"

	"github.com/pressly/goose/v3"
)

// migrationStepTimeout bounds one migration, so a statement stuck on a lock
// cannot hang start-up for ever.
const migrationStepTimeout = 5 * time.Minute

// MigrationContext returns the context a service passes to its store's
// start-up migrations. It ends after cfg.MigrateTimeout or on SIGINT/SIGTERM;
// Migrate then finishes the migration in hand and stops, so that a restart
// resumes from a recorded version.
func MigrationContext(ctx context.Context, cfg Config) (context.Context, context.CancelFunc) {
	timeout := cfg.MigrateTimeout
	if timeout <= 0 {
		timeout = DefaultMigrateTimeout
	}
	sigCtx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	out, cancel := context.WithTimeout(sigCtx, timeout)
	return out, func() {
		cancel()
		stop()
	}
}

// Migrate applies all pending SQL migrations from fsys, one at a time.
// fsys must contain .sql files at its root — use fs.Sub to strip a subdirectory prefix.
//
// ctx is consulted between migrations only. MySQL commits DDL as it goes, so a
// migration abandoned half-way leaves objects behind with no version recorded
// and can never be re-run. A process killed outright (SIGKILL, lost host) can
// still leave that state; the remedy then is to drop the schema.
func Migrate(ctx context.Context, db *sql.DB, fsys fs.FS) error {
	p, err := goose.NewProvider(goose.DialectMySQL, db, fsys)
	if err != nil {
		return err
	}
	return applyEach(ctx, func(stepCtx context.Context) error {
		_, err := p.UpByOne(stepCtx)
		return err
	}, migrationStepTimeout)
}

// applyEach calls step until it reports goose.ErrNoNextVersion, checking ctx
// before each call and giving each its own stepTimeout that ctx cannot cancel.
func applyEach(ctx context.Context, step func(context.Context) error, stepTimeout time.Duration) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		stepCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), stepTimeout)
		err := step(stepCtx)
		cancel()
		if errors.Is(err, goose.ErrNoNextVersion) {
			return nil
		}
		if err != nil {
			return err
		}
	}
}
