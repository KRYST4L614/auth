package authgrpc

import (
	"context"
	"errors"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	authAPI "auth_server2/gen/go/auth"
	"auth_server2/internal/repo"
)

type authServer struct {
	authAPI.UnimplementedAuthServer
	auth Auth
}

type Auth interface {
	Login(
		ctx context.Context,
		email string,
		password string,
		appID int,
	) (token string, err error)
	Register(
		ctx context.Context,
		email string,
		password string,
	) (userID int, err error)
	IsAdmin(
		ctx context.Context,
		userID int,
	) (isAdmin bool, err error)
}

func Register(gRPCServer *grpc.Server, auth Auth) {
	authAPI.RegisterAuthServer(gRPCServer, &authServer{auth: auth})
}

func (as *authServer) Login(
	ctx context.Context,
	in *authAPI.LoginRequest,
) (*authAPI.LoginResponse, error) {
	if err := credentialsNotEmpty(in.GetEmail(), in.GetPassword()); err != nil {
		return nil, err
	}

	if in.GetAppId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "app id is required")
	}

	token, err := as.auth.Login(ctx, in.GetEmail(), in.GetPassword(), int(in.GetAppId()))
	if err != nil {
		if errors.Is(err, repo.ErrAppNotFound) {
			return nil, status.Error(codes.InvalidArgument, "app with this id doesn't exists")
		}

		if errors.Is(err, repo.ErrUserNotFound) {
			return nil, status.Error(codes.InvalidArgument, "user doesn't exists")
		}

		return nil, status.Error(codes.Internal, "failed to login")
	}

	return &authAPI.LoginResponse{Token: token}, nil
}

func (as *authServer) Register(
	ctx context.Context,
	in *authAPI.RegisterRequest,
) (*authAPI.RegisterResponse, error) {
	if err := credentialsNotEmpty(in.GetEmail(), in.GetPassword()); err != nil {
		return nil, err
	}

	userID, err := as.auth.Register(ctx, in.GetEmail(), in.GetPassword())
	if err != nil {
		if errors.Is(err, repo.ErrUserExists) {
			return nil, status.Error(codes.InvalidArgument, "user with this email already exists")
		}

		return nil, status.Error(codes.Internal, "failed to registration")
	}

	return &authAPI.RegisterResponse{UserId: int64(userID)}, nil
}

func (as *authServer) IsAdmin(
	ctx context.Context,
	in *authAPI.IsAdminRequest,
) (*authAPI.IsAdminResponse, error) {
	isAdmin, err := as.auth.IsAdmin(ctx, int(in.GetUserId()))
	if err != nil {
		return nil, err
	}

	return &authAPI.IsAdminResponse{IsAdmin: isAdmin}, nil
}

func credentialsNotEmpty(email string, password string) error {
	if email == "" {
		return status.Error(codes.InvalidArgument, "email is required")
	}

	if password == "" {
		return status.Error(codes.InvalidArgument, "password is required")
	}

	return nil
}
