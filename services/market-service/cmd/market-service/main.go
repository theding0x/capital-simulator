// market-service models exchange and the emergence of money — where commodities
// meet one another as values and the universal equivalent crystallises.
// Capital Vol. I, Ch. 2: Exchange.
package main

import (
	"context"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/theding0x/capital-simulator/pkg/httpx"
	applog "github.com/theding0x/capital-simulator/pkg/log"
	pmysql "github.com/theding0x/capital-simulator/pkg/mysql"
	"github.com/theding0x/capital-simulator/services/market-service/internal/circuits"
	"github.com/theding0x/capital-simulator/services/market-service/internal/notify"
	"github.com/theding0x/capital-simulator/services/market-service/internal/store"
	"github.com/theding0x/capital-simulator/services/market-service/internal/transport/httpapi"
	"github.com/theding0x/capital-simulator/services/market-service/internal/valuation"
)

const serviceName = "market-service"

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
		defer func() {
			_ = mysqlDB.Close()
		}()
	}

	addr := getenv("SERVICE_ADDR", ":8083")
	srv := httpx.New(httpx.Config{Addr: addr}, logger)

	h := httpapi.New(st, logger)
	h.Notifier = notify.New(getenv("AGENT_SERVICE_URL", "http://agent-service:8082"))
	h.Valuer = valuation.New(getenv("COMMODITY_SERVICE_URL", "http://commodity-service:8081"))
	h.Circuits = circuits.New(getenv("SIMULATION_ENGINE_URL", "http://simulation-engine:8084"))
	httpapi.Register(srv, h)
	// The retry is waited for, so no pass outlives the database.
	var retry sync.WaitGroup
	retryCtx, stopRetry := context.WithCancel(ctx)
	defer func() {
		stopRetry()
		retry.Wait()
	}()
	retry.Add(1)
	go func() {
		defer retry.Done()
		// Send again the settlements agent-service did not take (#597).
		tick := time.NewTicker(30 * time.Second)
		defer tick.Stop()
		for {
			select {
			case <-retryCtx.Done():
				return
			case <-tick.C:
				h.SettlePending(retryCtx)
			}
		}
	}()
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

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
