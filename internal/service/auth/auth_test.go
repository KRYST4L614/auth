package auth

import (
	"auth_server2/internal/domain"
	"auth_server2/internal/repo"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"go.uber.org/mock/gomock"
	"golang.org/x/crypto/bcrypt"
)

func TestAuthService(t *testing.T) {
	suite.Run(t, new(AuthServiceTestSuite))
}

type AuthServiceTestSuite struct {
	suite.Suite
	ctrl          *gomock.Controller
	userStorage   *MockUserSaver
	userProvider  *MockUserProvider
	appProvider   *MockAppProvider
	authService   *Service
	ctx           context.Context
}

func (s *AuthServiceTestSuite) SetupTest() {
	s.ctrl = gomock.NewController(s.T())
	s.userStorage = NewMockUserSaver(s.ctrl)
	s.userProvider = NewMockUserProvider(s.ctrl)
	s.appProvider = NewMockAppProvider(s.ctrl)
	s.authService = NewService(
		nil,
		s.userStorage,
		s.userProvider,
		s.appProvider,
		10*time.Second,
	)
	s.ctx = context.Background()
}

func (s *AuthServiceTestSuite) TearDownTest() {
	s.ctrl.Finish()
}

func (s *AuthServiceTestSuite) generatePasswordHash(password string) []byte {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	s.Require().NoError(err)
	return hash
}

// ==================== Login Tests ====================

type LoginTest struct {
	name        string
	email       string
	password    string
	appId       int
	setupMocks  func()
	expectError bool
}

func (s *AuthServiceTestSuite) TestLogin_Success() {
	email := "test@mail.com"
	password := "password"
	appId := 1

	s.appProvider.EXPECT().
		App(s.ctx, appId).
		Return(&domain.App{
			ID:     appId,
			Secret: "secret",
		}, nil)

	s.userProvider.EXPECT().
		UserByEmail(s.ctx, email).
		Return(&domain.User{
			ID:       1,
			Email:    email,
			PassHash: s.generatePasswordHash(password),
		}, nil)

	token, err := s.authService.Login(s.ctx, email, password, appId)

	s.NoError(err)
	s.NotEmpty(token)
}

func (s *AuthServiceTestSuite) TestLogin_PasswordMismatch() {
	email := "test@mail.com"
	password := "password"
	appId := 1

	s.userProvider.EXPECT().
		UserByEmail(s.ctx, email).
		Return(&domain.User{
			ID:       1,
			Email:    email,
			PassHash: s.generatePasswordHash("wrongpassword"),
		}, nil)

	token, err := s.authService.Login(s.ctx, email, password, appId)

	s.Error(err)
	s.Empty(token)
	s.Contains(err.Error(), "invalid")
}

func (s *AuthServiceTestSuite) TestLogin_UserNotFound() {
	email := "test@mail.com"
	password := "password"
	appId := 1

	s.userProvider.EXPECT().
		UserByEmail(s.ctx, email).
		Return(nil, repo.ErrUserNotFound)

	token, err := s.authService.Login(s.ctx, email, password, appId)

	s.Error(err)
	s.Empty(token)
	s.True(errors.Is(err, repo.ErrUserNotFound))
}

func (s *AuthServiceTestSuite) TestLogin_UserProviderError() {
	email := "test@mail.com"
	password := "password"
	appId := 1

	s.userProvider.EXPECT().
		UserByEmail(s.ctx, email).
		Return(nil, errors.New("database error"))

	token, err := s.authService.Login(s.ctx, email, password, appId)

	s.Error(err)
	s.Empty(token)
	s.Contains(err.Error(), "database error")
}

func (s *AuthServiceTestSuite) TestLogin_AppNotFound() {
	email := "test@mail.com"
	password := "password"
	appId := 1

	s.appProvider.EXPECT().
		App(s.ctx, appId).
		Return(nil, repo.ErrAppNotFound)

	token, err := s.authService.Login(s.ctx, email, password, appId)

	s.Error(err)
	s.Empty(token)
	s.True(errors.Is(err, repo.ErrAppNotFound))
}

func (s *AuthServiceTestSuite) TestLogin_AppProviderError() {
	email := "test@mail.com"
	password := "password"
	appId := 1

	s.appProvider.EXPECT().
		App(s.ctx, appId).
		Return(nil, errors.New("app service error"))

	token, err := s.authService.Login(s.ctx, email, password, appId)

	s.Error(err)
	s.Empty(token)
	s.Contains(err.Error(), "app service error")
}

// ==================== Register Tests ====================

func (s *AuthServiceTestSuite) TestRegister_Success() {
	email := "test@mail.com"
	password := "password"

	s.userStorage.EXPECT().
		SaveUser(s.ctx, email, gomock.Any()).
		Return(&domain.User{
			ID:    1,
			Email: email,
		}, nil)

	userID, err := s.authService.Register(s.ctx, email, password)

	s.NoError(err)
	s.Equal(int64(1), userID)
}

func (s *AuthServiceTestSuite) TestRegister_UserAlreadyExists() {
	email := "test@mail.com"
	password := "password"

	s.userStorage.EXPECT().
		SaveUser(s.ctx, email, gomock.Any()).
		Return(nil, repo.ErrUserExists)

	userID, err := s.authService.Register(s.ctx, email, password)

	s.Error(err)
	s.Equal(int64(0), userID)
	s.True(errors.Is(err, repo.ErrUserExists))
}

func (s *AuthServiceTestSuite) TestRegister_StorageError() {
	email := "test@mail.com"
	password := "password"

	s.userStorage.EXPECT().
		SaveUser(s.ctx, email, gomock.Any()).
		Return(nil, errors.New("storage error"))

	userID, err := s.authService.Register(s.ctx, email, password)

	s.Error(err)
	s.Equal(int64(0), userID)
	s.Contains(err.Error(), "storage error")
}

// ==================== Table-Driven Tests with Suite (альтернативный подход) ====================

type LoginTableTest struct {
	name        string
	email       string
	password    string
	appId       int
	setupMock   func(s *AuthServiceTestSuite)
	expectError bool
	errorType   error
}

func (s *AuthServiceTestSuite) TestLogin_TableDriven() {
	tests := []LoginTableTest{
		{
			name:     "successful login",
			email:    "test@mail.com",
			password: "password",
			appId:    1,
			setupMock: func(s *AuthServiceTestSuite) {
				s.appProvider.EXPECT().
					App(s.ctx, 1).
					Return(&domain.App{
						ID:     1,
						Secret: "secret",
					}, nil)

				s.userProvider.EXPECT().
					UserByEmail(s.ctx, "test@mail.com").
					Return(&domain.User{
						ID:       1,
						Email:    "test@mail.com",
						PassHash: s.generatePasswordHash("password"),
					}, nil)
			},
			expectError: false,
		},
		{
			name:     "user not found",
			email:    "notfound@mail.com",
			password: "password",
			appId:    1,
			setupMock: func(s *AuthServiceTestSuite) {
				s.userProvider.EXPECT().
					UserByEmail(s.ctx, "notfound@mail.com").
					Return(nil, repo.ErrUserNotFound)
			},
			expectError: true,
			errorType:   repo.ErrUserNotFound,
		},
		{
			name:     "app not found",
			email:    "test@mail.com",
			password: "password",
			appId:    999,
			setupMock: func(s *AuthServiceTestSuite) {
				s.appProvider.EXPECT().
					App(s.ctx, 999).
					Return(nil, repo.ErrAppNotFound)
			},
			expectError: true,
			errorType:   repo.ErrAppNotFound,
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			// Создаем новый controller для каждого subtest
			ctrl := gomock.NewController(s.T())
			defer ctrl.Finish()

			userStorage := NewMockUserSaver(ctrl)
			userProvider := NewMockUserProvider(ctrl)
			appProvider := NewMockAppProvider(ctrl)

			authService := NewService(nil, userStorage, userProvider, appProvider, 10*time.Second)

			if tt.setupMock != nil {
				// Временный suite для настройки моков
				tempSuite := &AuthServiceTestSuite{
					userProvider: userProvider,
					appProvider:  appProvider,
					ctx:          s.ctx,
				}
				tt.setupMock(tempSuite)
			}

			token, err := authService.Login(s.ctx, tt.email, tt.password, tt.appId)

			if tt.expectError {
				s.Error(err)
				if tt.errorType != nil {
					s.True(errors.Is(err, tt.errorType))
				}
				s.Empty(token)
			} else {
				s.NoError(err)
				s.NotEmpty(token)
			}
		})
	}
}

// ==================== Test Registration Table-Driven ====================

func (s *AuthServiceTestSuite) TestRegister_TableDriven() {
	tests := []struct {
		name        string
		email       string
		password    string
		setupMock   func(storage *MockUserSaver)
		expectError bool
		expectedID  int64
	}{
		{
			name:     "successful registration",
			email:    "newuser@mail.com",
			password: "password",
			setupMock: func(storage *MockUserSaver) {
				storage.EXPECT().
					SaveUser(s.ctx, "newuser@mail.com", gomock.Any()).
					Return(&domain.User{ID: 42, Email: "newuser@mail.com"}, nil)
			},
			expectError: false,
			expectedID:  42,
		},
		{
			name:     "user already exists",
			email:    "existing@mail.com",
			password: "password",
			setupMock: func(storage *MockUserSaver) {
				storage.EXPECT().
					SaveUser(s.ctx, "existing@mail.com", gomock.Any()).
					Return(nil, repo.ErrUserExists)
			},
			expectError: true,
			expectedID:  0,
		},
		{
			name:     "storage error",
			email:    "user@mail.com",
			password: "password",
			setupMock: func(storage *MockUserSaver) {
				storage.EXPECT().
					SaveUser(s.ctx, "user@mail.com", gomock.Any()).
					Return(nil, errors.New("connection failed"))
			},
			expectError: true,
			expectedID:  0,
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			ctrl := gomock.NewController(s.T())
			defer ctrl.Finish()

			userStorage := NewMockUserSaver(ctrl)
			userProvider := NewMockUserProvider(ctrl)
			appProvider := NewMockAppProvider(ctrl)

			if tt.setupMock != nil {
				tt.setupMock(userStorage)
			}

			authService := NewService(nil, userStorage, userProvider, appProvider, 10*time.Second)
			userID, err := authService.Register(s.ctx, tt.email, tt.password)

			if tt.expectError {
				s.Error(err)
				s.Equal(int64(0), userID)
			} else {
				s.NoError(err)
				s.Equal(tt.expectedID, userID)
			}
		})
	}
}
