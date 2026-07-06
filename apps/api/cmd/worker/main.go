package main

import (
	"log/slog"
	"os"

	"github.com/hibiken/asynq"
	"github.com/nhathuoc/saas/apps/api/internal/config"
	"github.com/nhathuoc/saas/apps/api/internal/jobs"
)

func main() {
	cfg := config.Load()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	server := asynq.NewServer(
		asynq.RedisClientOpt{Addr: cfg.RedisAddr},
		asynq.Config{Concurrency: 5},
	)

	mux := asynq.NewServeMux()
	jobs.RegisterHandlers(mux, logger)

	logger.Info("worker listening", "redis", cfg.RedisAddr)
	if err := server.Run(mux); err != nil {
		logger.Error("worker failed", "error", err)
		os.Exit(1)
	}
}
