package main

import (
	"auth_server2/internal/app"
	"auth_server2/internal/config"
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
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

	storageContext, cancel := context.WithCancel(context.Background())

	application := app.New(storageContext, log, *cfg)

	go application.GRPCServer.MustRun()

	<-stop

	application.GRPCServer.Stop()
	cancel()
	log.Info("app stopped")

	// TODO: инициализировать приложение (которое инициализирует подключение к БД, используя конфиг)
	// TODO: запустить gRPC-сервер приложения
}

// setupLogger setup logger depends of environment value from config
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
