package mysql

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/pressly/goose/v3"
)

// MySQL does not roll DDL back, so a migration cut off by the start-up budget
// leaves its tables behind with no version recorded, and every restart then
// fails on "already exists". The budget must therefore stop the run only
// between migrations.
func TestApplyEach_DeadlineNeverCutsAMigration(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	started, finished := 0, 0
	step := func(stepCtx context.Context) error {
		started++
		cancel() // the budget runs out in the middle of this migration
		if err := stepCtx.Err(); err != nil {
			return err
		}
		finished++
		return nil
	}

	err := applyEach(ctx, step, time.Minute)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if started != 1 || finished != 1 {
		t.Fatalf("started, finished = %d, %d; want 1, 1", started, finished)
	}
}

func TestApplyEach_RunsUntilNoNextVersion(t *testing.T) {
	t.Parallel()
	calls := 0
	step := func(context.Context) error {
		calls++
		if calls > 3 {
			return goose.ErrNoNextVersion
		}
		return nil
	}
	if err := applyEach(context.Background(), step, time.Minute); err != nil {
		t.Fatalf("err = %v", err)
	}
	if calls != 4 {
		t.Fatalf("calls = %d, want 4", calls)
	}
}

func TestApplyEach_HungMigrationIsStillBounded(t *testing.T) {
	t.Parallel()
	step := func(stepCtx context.Context) error {
		<-stepCtx.Done()
		return stepCtx.Err()
	}
	err := applyEach(context.Background(), step, 10*time.Millisecond)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want context.DeadlineExceeded", err)
	}
}

func TestConfigFromEnv_MigrateTimeout(t *testing.T) {
	cases := []struct {
		env  string
		want time.Duration
	}{
		{"", DefaultMigrateTimeout},
		{"90s", 90 * time.Second},
		{"nonsense", DefaultMigrateTimeout},
		{"-1s", DefaultMigrateTimeout},
		{"24h", MaxMigrateTimeout},
	}
	for _, tc := range cases {
		t.Setenv("MYSQL_MIGRATE_TIMEOUT", tc.env)
		if got := ConfigFromEnv("finance").MigrateTimeout; got != tc.want {
			t.Errorf("MYSQL_MIGRATE_TIMEOUT=%q: got %v, want %v", tc.env, got, tc.want)
		}
	}
}
