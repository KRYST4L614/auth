package jwt

import (
	"auth_server2/internal/domain/models"
	"github.com/golang-jwt/jwt/v5"
	"time"
)

// NewToken создаёт новый токен с данными о пользователе, проложении и времени жизни
func NewToken(user models.User, app models.App, duration time.Duration) (string, error) {
	token := jwt.New(jwt.SigningMethodHS256)

	claims := token.Claims.(jwt.MapClaims)
	claims["uid"] = user.ID
	claims["app_id"] = app.ID
	claims["exp"] = time.Now().Add(duration).Unix()

	tokenString, err := token.SignedString([]byte(app.Secret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
