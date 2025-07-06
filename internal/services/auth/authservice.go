package auth

import (
	"auth_server2/internal/domain/models"
	"auth_server2/internal/lib/jwt"
	"auth_server2/internal/storage"
	"context"
	"errors"
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"log/slog"
	"time"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type UserSaver interface {
	SaveUser(
		ctx context.Context,
		email string,
		passHash []byte,
	) (user *models.User, err error)
}

type UserProvider interface {
	UserByEmail(
		ctx context.Context,
		email string,
	) (user *models.User, err error)

	UserById(
		ctx context.Context,
		uid int,
	) (user *models.User, err error)
}

type AppProvider interface {
	App(
		ctx context.Context,
		appID int,
	) (app *models.App, err error)
}

type AuthService struct {
	log          *slog.Logger
	userSaver    UserSaver
	userProvider UserProvider
	appProvider  AppProvider
	tokenTTL     time.Duration
}

func New(
	log *slog.Logger,
	userSaver UserSaver,
	userProvider UserProvider,
	appProvider AppProvider,
	tokenTTL time.Duration,
) *AuthService {
	return &AuthService{
		log:          log,
		userSaver:    userSaver,
		userProvider: userProvider,
		appProvider:  appProvider,
		tokenTTL:     tokenTTL,
	}
}

func (as AuthService) Register(
	ctx context.Context,
	email string,
	password string,
) (int, error) {
	const op = "AuthService.Register"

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

func (as AuthService) Login(
	ctx context.Context,
	email string,
	password string,
	appID int,
) (string, error) {
	const op = "AuthService.Login"

	log := as.log.With(
		slog.String("op", op),
		slog.String("email", email),
		slog.Int("appID", appID),
	)

	log.Info("try to login user")

	user, err := as.userProvider.UserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, storage.ErrUserNotFound) {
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
		if errors.Is(err, storage.ErrAppNotFound) {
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

func (as AuthService) IsAdmin(
	ctx context.Context,
	userID int,
) (isAdmin bool, err error) {
	const op = "AuthService.IsAdmin"

	log := as.log.With(
		slog.String("op", op),
		slog.Int("uid", userID),
	)

	log.Info("try to recognise is admin user")

	_, err = as.userProvider.UserById(ctx, userID)
	if err != nil {
		if errors.Is(err, storage.ErrUserNotFound) {
			log.Info("user doesn't exists", slog.String("error", err.Error()))

			return false, fmt.Errorf("%s:%w", op, err)
		}
		log.Info("failed to get user", slog.String("error", err.Error()))

		return false, fmt.Errorf("%s:%w", op, err)
	}

	return false, nil
}
