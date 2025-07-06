package app

import (
	grpcapp "auth_server2/internal/app/grpc"
	"auth_server2/internal/config"
	"auth_server2/internal/services/auth"
	"auth_server2/internal/storage/psql"
	"context"
	"log/slog"
)

type App struct {
	GRPCServer *grpcapp.App
}

func New(
	ctx context.Context,
	log *slog.Logger,
	cfg config.Config,
) *App {
	storage, err := psql.NewPSQLStorage(ctx, cfg.DB)
	if err != nil {
		panic(err)
	}

	authService := auth.New(
		log,
		storage,
		storage,
		storage,
		cfg.TokenTTL,
	)

	gRPCApp := grpcapp.New(log, authService, cfg.GRPC.Port)

	return &App{
		GRPCServer: gRPCApp,
	}
}
