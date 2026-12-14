// finance-service models the distribution of surplus-value among capitals —
// profit, the average rate of profit, prices of production, rent, interest,
// fictitious capital, and the trinity formula. This is Capital Vol. III
// territory; the service is scaffolded empty in foundation Phase 3 and grows
// per chapter as Vol. III PRs land.
package main

import (
	"context"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/theding0x/capital-simulator/pkg/httpx"
	applog "github.com/theding0x/capital-simulator/pkg/log"
	pmysql "github.com/theding0x/capital-simulator/pkg/mysql"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/pnode"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/store"
	"github.com/theding0x/capital-simulator/services/finance-service/internal/transport/httpapi"
)

const serviceName = "finance-service"

func main() {
	logger := applog.New(serviceName)
	applog.SetDefault(logger)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	st, mysqlDB, err := openStore(ctx, logger)
	if err != nil {
		logger.Error("could not open any store", "err", err)
		os.Exit(1)
	}
	if mysqlDB != nil {
		defer func() { _ = mysqlDB.Close() }()
	}

	addr := getenv("SERVICE_ADDR", ":8085")
	srv := httpx.New(httpx.Config{Addr: addr}, logger)

	h := httpapi.New(st, logger)
	h.PNode = newPNodeReader(logger)
	httpapi.Register(srv, h)
	srv.MarkReady(true)

	if err := srv.Run(ctx); err != nil {
		logger.Error("server exited with error", "err", err)
		os.Exit(1)
	}
}

func openStore(ctx context.Context, logger *slog.Logger) (store.Store, *pmysql.DB, error) {
	if strings.EqualFold(os.Getenv("MYSQL_DISABLED"), "true") {
		logger.Warn("MYSQL_DISABLED=true; using in-memory store")
		return store.NewMemory(), nil, nil
	}

	cfg := pmysql.ConfigFromEnv(serviceName)
	dialCtx, cancel := context.WithTimeout(ctx, cfg.ConnectTimeout)
	defer cancel()

	cli, err := pmysql.Connect(dialCtx, cfg)
	if err != nil {
		if strings.EqualFold(os.Getenv("FALLBACK_MEMORY"), "true") {
			logger.Warn("mysql connect failed; falling back to in-memory store", "err", err)
			return store.NewMemory(), nil, nil
		}
		return nil, nil, err
	}

	initCtx, initCancel := context.WithTimeout(ctx, 30*time.Second)
	defer initCancel()

	mstore, err := store.NewMySQL(initCtx, cli.SQL)
	if err != nil {
		_ = cli.Close()
		return nil, nil, err
	}
	logger.Info("mysql store ready", "dsn", cfg.RedactedDSN())
	return mstore, cli, nil
}

// newPNodeReader returns the simulation-engine client that lets distribution
// records be bounded by the surplus-value produced in P (#579, R-4a1fcc). The
// client dials lazily, so an unreachable simulation-engine never blocks start-up;
// SIMULATION_ENGINE_URL=off disables the feature (a request naming a
// money_circuit_id then returns 503).
func newPNodeReader(logger *slog.Logger) pnode.Reader {
	url := getenv("SIMULATION_ENGINE_URL", "http://simulation-engine:8084")
	if strings.EqualFold(url, "off") {
		logger.Warn("SIMULATION_ENGINE_URL=off; P-node surplus checks disabled")
		return nil
	}
	return pnode.New(url)
}

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
