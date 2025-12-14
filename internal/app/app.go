package app

import (
	grpcapp "auth_server2/internal/app/grpc"
	httpapp "auth_server2/internal/app/http"
	"auth_server2/internal/config"
	"auth_server2/internal/repo/psql"
	"auth_server2/internal/service/auth"
	"context"
	"log/slog"
)

type App struct {
	GRPCServer *grpcapp.App
	HTTPServer *httpapp.App
	cancel     context.CancelFunc
}

func New(
	log *slog.Logger,
	cfg config.Config,
) *App {
	ctx, cancel := context.WithCancel(context.Background())
	storage, err := psql.New(ctx, cfg.DB)
	if err != nil {
		panic(err)
	}

	authService := auth.NewService(
		log,
		storage,
		storage,
		storage,
		cfg.TokenTTL,
	)

	return &App{
		GRPCServer: grpcapp.New(log, authService, cfg.GRPC.Port),
		HTTPServer: httpapp.New(log, 9090, cfg.GRPC.Port, ctx),
		cancel:     cancel,
	}
}

func (a *App) Stop() {
	a.GRPCServer.Stop()
	a.cancel()
}
