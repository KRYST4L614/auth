package httpapp

import (
	authAPI "auth_server2/gen/go/auth"
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type App struct {
	log  *slog.Logger
	httpPort int
	mux  *runtime.ServeMux
	ctx  context.Context
}

func New(log *slog.Logger, httpPort int, gRPCPort int, ctx context.Context) *App {
	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	if err := authAPI.RegisterAuthHandlerFromEndpoint(ctx, mux, fmt.Sprintf(":%d", gRPCPort), opts); err != nil {
		panic(err)
	}

	return &App{
		log:  log.With("component", "app.http"),
		httpPort: httpPort,
		mux:  mux,
		ctx:  ctx,
	}
}

func (a *App) MustRun() {
	a.log.InfoContext(a.ctx, "HTTP server starting...")
	if err := a.Run(); err != nil {
		panic(err)
	}
}

func (a *App) Run() error {
	const op = "app.http.Run"
	log := a.log.With(
		slog.String("op", op),
		slog.Int("port", a.httpPort),
	)

	log.InfoContext(a.ctx, "try to start http proxy")

	return http.ListenAndServe(fmt.Sprintf(":%d", a.httpPort), a.mux)
}
