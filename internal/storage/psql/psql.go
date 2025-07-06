package psql

import (
	"auth_server2/internal/config"
	"auth_server2/internal/domain/models"
	"context"
	"fmt"
	"github.com/jackc/pgx/v4/pgxpool"
)

type Storage struct {
	dbPool *pgxpool.Pool
}

func NewPSQLStorage(ctx context.Context, cfg config.DBConfig) (*Storage, error) {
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
) (int, error) {
	var uid int

	err := s.dbPool.QueryRow(
		ctx,
		`INSERT INTO users (email, passHash) VALUES ($1, $2) RETURNING *`, email, passHash,
	).Scan(&uid)

	if err != nil {
		return 0, err
	}

	return uid, nil
}

func (s *Storage) UserByEmail(
	ctx context.Context,
	email string,
) (*models.User, error) {
	var user models.User

	err := s.dbPool.QueryRow(
		ctx,
		`SELECT * FROM users WHERE email = $1`, email,
	).Scan(&user.ID, &user.Email, &user.PassHash)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *Storage) UserById(
	ctx context.Context,
	uid int,
) (*models.User, error) {
	var user models.User

	err := s.dbPool.QueryRow(
		ctx,
		`SELECT * FROM users WHERE id = $1`, uid,
	).Scan(&user.ID, &user.Email, &user.PassHash)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *Storage) App(
	ctx context.Context,
	appID int,
) (*models.App, error) {
	var app models.App

	err := s.dbPool.QueryRow(
		ctx,
		`SELECT * FROM apps WHERE id = $1`, appID,
	).Scan(&app.ID, &app.Name, &app.Secret)

	if err != nil {
		return nil, err
	}

	return &app, nil
}
