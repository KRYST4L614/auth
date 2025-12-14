package psql

import (
	"auth_server2/internal/config"
	"auth_server2/internal/domain"
	"auth_server2/internal/repo"
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgconn"
	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
)

const (
	duplicateKeyCode = "23505"
)

type Storage struct {
	dbPool *pgxpool.Pool
}

func New(ctx context.Context, cfg config.DBConfig) (*Storage, error) {
	connect := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		cfg.Username,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Name,
	)

	pool, err := pgxpool.Connect(ctx, connect)
	if err != nil {
		return nil, err
	}

	err = pool.Ping(ctx)
	if err != nil {
		return nil, err
	}

	return &Storage{dbPool: pool}, nil
}

func (s *Storage) SaveUser(
	ctx context.Context,
	email string,
	passHash []byte,
) (*domain.User, error) {
	var user domain.User

	err := s.dbPool.QueryRow(
		ctx,
		`INSERT INTO users (email, pass_hash) VALUES ($1, $2) RETURNING *`, email, passHash,
	).Scan(&user.ID, &user.Email, &user.PassHash)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr); pgErr.Code == duplicateKeyCode {
			return nil, repo.ErrUserExists
		}

		return nil, err
	}

	return &user, nil
}

func (s *Storage) UserByEmail(
	ctx context.Context,
	email string,
) (*domain.User, error) {
	var user domain.User

	err := s.dbPool.QueryRow(
		ctx,
		`SELECT * FROM users WHERE email = $1`, email,
	).Scan(&user.ID, &user.Email, &user.PassHash)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repo.ErrUserNotFound
		}
		return nil, err
	}

	return &user, nil
}

func (s *Storage) UserById(
	ctx context.Context,
	uid int,
) (*domain.User, error) {
	var user domain.User

	err := s.dbPool.QueryRow(
		ctx,
		`SELECT * FROM users WHERE id = $1`, uid,
	).Scan(&user.ID, &user.Email, &user.PassHash)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repo.ErrUserNotFound
		}

		return nil, err
	}

	return &user, nil
}

func (s *Storage) App(
	ctx context.Context,
	appID int,
) (*domain.App, error) {
	var app domain.App

	err := s.dbPool.QueryRow(
		ctx,
		`SELECT * FROM apps WHERE id = $1`, appID,
	).Scan(&app.ID, &app.Name, &app.Secret)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repo.ErrAppNotFound
		}

		return nil, err
	}

	return &app, nil
}
