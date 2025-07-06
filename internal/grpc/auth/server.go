package authgrpc

import (
	"auth_server2/internal/storage"
	"context"
	"errors"
	ssov1 "github.com/KRYST4L614/auth_service_protos/gen/go/sso"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// authServer структура, которая будет реализовывать функционал API gRPC сервера
type authServer struct {
	ssov1.UnimplementedAuthServer //представляет собой некую пустую имплементацию всех методов gRPC сервиса.
	// Использование этой структуры помогает обеспечить обратную совместимость при изменении .proto файла.
	//Если мы добавим новый метод в наш .proto файл и заново сгенерируем код, но не реализуем этот метод в serverAPI,
	//то благодаря встраиванию UnimplementedAuthServer наш код все равно будет компилироваться, а новый метод просто
	//вернет ошибку "Not implemented".
	auth Auth
}

// Auth интерфейс сервиса из сервисного слоя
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

// Register регистрирует serverAPI в gRPCServer
func Register(gRPCServer *grpc.Server, auth Auth) {
	ssov1.RegisterAuthServer(gRPCServer, &authServer{auth: auth})
}

// Login осуществляет логин пользователя, возвращает ssov1.LoginResponse с токеном. В случае, если пришел пустой пароль/
// email/appID или произошла ошибка на стороне сервиса - возвращается ошибка.
func (as *authServer) Login(
	ctx context.Context,
	in *ssov1.LoginRequest,
) (*ssov1.LoginResponse, error) {
	if err := credentialsNotEmpty(in.GetEmail(), in.GetPassword()); err != nil {
		return nil, err
	}

	if in.GetAppId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "app id is required")
	}

	token, err := as.auth.Login(ctx, in.GetEmail(), in.GetPassword(), int(in.GetAppId()))
	if err != nil {
		if errors.Is(err, storage.ErrAppNotFound) {
			return nil, status.Error(codes.InvalidArgument, "app with this id doesn't exists")
		}

		if errors.Is(err, storage.ErrUserNotFound) {
			return nil, status.Error(codes.InvalidArgument, "user doesn't exists")
		}

		return nil, status.Error(codes.Internal, "failed to login")
	}

	return &ssov1.LoginResponse{Token: token}, nil
}

// Register - осуществляет регистрацию нового пользователя, если его ещё не существует. В случае, если пришел пустой
// пароль/email/appID, пользователь уже существует или произошла другая ошибка на стороне сервиса - возвращается ошибка.
func (as *authServer) Register(
	ctx context.Context,
	in *ssov1.RegisterRequest,
) (*ssov1.RegisterResponse, error) {
	if err := credentialsNotEmpty(in.GetEmail(), in.GetPassword()); err != nil {
		return nil, err
	}

	userID, err := as.auth.Register(ctx, in.GetEmail(), in.GetPassword())
	if err != nil {
		if errors.Is(err, storage.ErrUserExists) {
			return nil, status.Error(codes.InvalidArgument, "user with this email already exists")
		}

		return nil, status.Error(codes.Internal, "failed to registration")
	}

	return &ssov1.RegisterResponse{UserId: int64(userID)}, nil
}

// IsAdmin проверяет админ ли пользователь.
func (as *authServer) IsAdmin(
	ctx context.Context,
	in *ssov1.IsAdminRequest,
) (*ssov1.IsAdminResponse, error) {
	if in.GetUserId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "userID is required")
	}

	isAdmin, err := as.auth.IsAdmin(ctx, int(in.GetUserId()))
	if err != nil {
		if errors.Is(err, storage.ErrUserNotFound) {
			return nil, status.Error(codes.InvalidArgument, "user doesn't exists")
		}

		return nil, status.Error(codes.Internal, "failed to recognise user")
	}

	return &ssov1.IsAdminResponse{IsAdmin: isAdmin}, nil
}

// credentialsNotEmpty - проверяет, что переданные email и пароль не пустые. В случае, если пароль/email пустые
// возвращается соответствующие ошибки.
func credentialsNotEmpty(email string, password string) error {
	if email == "" {
		return status.Error(codes.InvalidArgument, "email is required")
	}

	if password == "" {
		return status.Error(codes.InvalidArgument, "password is required")
	}

	return nil
}
