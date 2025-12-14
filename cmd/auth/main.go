package main

import (
	"auth_server2/internal/app"
	"auth_server2/internal/config"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const (
	envLocal = "local"
	envDev   = "dev"
	envProd  = "prod"
)

func main() {
	stop := make(chan os.Signal, 1)

	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	cfg := config.MustLoad()

	log := setupLogger(cfg.Env)

	application := app.New(log, *cfg)

	go func() {
		application.GRPCServer.MustRun()
	}()

	time.Sleep(1000 * time.Millisecond)

	go func() {
		application.HTTPServer.MustRun()
	}()

	<-stop

	application.Stop()

	log.Info("app gracefully stopped")
}

func setupLogger(env string) *slog.Logger {
	var log *slog.Logger

	switch env {
	case envLocal:
		{
			log = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
		}
	case envDev:
		{
			log = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
		}
	case envProd:
		{
			log = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
		}
	}

	return log
}
