package auth

import (
	"auth_server2/internal/domain"
	"auth_server2/internal/pkg/jwt"
	"auth_server2/internal/repo"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

//go:generate mockgen -destination=mock_auth.go -package=auth . UserSaver,UserProvider,AppProvider

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type UserSaver interface {
	SaveUser(
		ctx context.Context,
		email string,
		passHash []byte,
	) (user *domain.User, err error)
}

type UserProvider interface {
	UserByEmail(
		ctx context.Context,
		email string,
	) (user *domain.User, err error)

	UserById(
		ctx context.Context,
		uid int,
	) (user *domain.User, err error)
}

type AppProvider interface {
	App(
		ctx context.Context,
		appID int,
	) (app *domain.App, err error)
}

type Service struct {
	log          *slog.Logger
	userSaver    UserSaver
	userProvider UserProvider
	appProvider  AppProvider
	tokenTTL     time.Duration
}

func NewService(
	log *slog.Logger,
	userSaver UserSaver,
	userProvider UserProvider,
	appProvider AppProvider,
	tokenTTL time.Duration,
) *Service {
	return &Service{
		log:          log.With("component", "service.auth"),
		userSaver:    userSaver,
		userProvider: userProvider,
		appProvider:  appProvider,
		tokenTTL:     tokenTTL,
	}
}

func (as *Service) Register(
	ctx context.Context,
	email string,
	password string,
) (int, error) {
	const op = "Service.Register"

	log := as.log.With(
		slog.String("op", op),
		slog.String("email", email),
	)

	log.Info("registration user")

	passHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Error("failed to generate password hash", slog.String("error", err.Error()))

		return 0, fmt.Errorf("%s:%w", op, err)
	}

	user, err := as.userSaver.SaveUser(ctx, email, passHash)
	if err != nil {
		log.Error("failed to save new user", slog.String("error", err.Error()))

		return 0, fmt.Errorf("%s:%w", op, err)
	}

	return user.ID, nil
}

func (as *Service) Login(
	ctx context.Context,
	email string,
	password string,
	appID int,
) (string, error) {
	const op = "Service.Login"

	log := as.log.With(
		slog.String("op", op),
		slog.String("email", email),
		slog.Int("appID", appID),
	)

	log.Info("try to login user")

	user, err := as.userProvider.UserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			log.Warn("user doesn't exists", slog.String("error", err.Error()))

			return "", fmt.Errorf("%s:%w", op, err)
		}

		log.Error("failed to get user", slog.String("error", err.Error()))

		return "", fmt.Errorf("%s:%w", op, err)
	}

	if err := bcrypt.CompareHashAndPassword(user.PassHash, []byte(password)); err != nil {
		log.Info("invalid credentials", slog.String("error", ErrInvalidCredentials.Error()))

		return "", fmt.Errorf("%s:%w", op, ErrInvalidCredentials)
	}

	app, err := as.appProvider.App(ctx, appID)
	if err != nil {
		if errors.Is(err, repo.ErrAppNotFound) {
			log.Info("app not found")

			return "", fmt.Errorf("%s:%w", op, err)
		}
		log.Info("failed to get app", slog.String("error", err.Error()))

		return "", fmt.Errorf("%s:%w", op, err)
	}

	log.Info("user logged in successfully")

	token, err := jwt.NewToken(*user, *app, as.tokenTTL)
	if err != nil {
		as.log.Info("failed to generate JWT token", slog.String("error", err.Error()))

		return "", fmt.Errorf("%s:%w", op, err)
	}

	return token, nil
}

func (as *Service) IsAdmin(
	ctx context.Context,
	userID int,
) (isAdmin bool, err error) {
	const op = "Service.IsAdmin"

	log := as.log.With(
		slog.String("op", op),
		slog.Int("uid", userID),
	)

	log.Info("try to recognise is admin user")

	if userID == 0 {
		return false, status.Error(codes.InvalidArgument, "userID is required")
	}

	_, err = as.userProvider.UserById(ctx, userID)
	if err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			log.Info("user doesn't exists", slog.String("error", err.Error()))

			return false, status.Error(codes.NotFound, "user doesn't exists")
		}
		log.Info("failed to get user", slog.String("error", err.Error()))

		return false, fmt.Errorf("%s:%w", op, err)
	}

	return false, nil
}
