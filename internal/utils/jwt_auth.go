package utils

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte("secret")

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("token has expired")
)

func GenerateAccessToken(userLogin string) (string, error) {
	expired := time.Now().Add(3 * time.Minute).Unix()
	claims := jwt.MapClaims{
		"sub": userLogin,
		"exp": expired,
		"iat": time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	sigStr, err := token.SignedString(jwtSecret)

	if err != nil {
		return "", err
	}
	return sigStr, nil
}

func GenerateRefreshToken(userLogin string) (string, error) {
	expired := time.Now().Add(30 * 24 * time.Hour).Unix()
	claims := jwt.MapClaims{
		"sub":  userLogin,
		"exp":  expired,
		"iat":  time.Now().Unix(),
		"type": "refresh",
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

type RefreshClaims struct {
	Code string `json:"sub"`
	jwt.RegisteredClaims
}

// Функция: принимает refresh-токен, возвращает userID
func ParseRefreshToken(tokenString string) (*string, error) {
	token, err := jwt.ParseWithClaims(tokenString, &RefreshClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Проверка алгоритма
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return jwtSecret, nil
	})

	if err != nil {
		// Проверка на истечение срока
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*RefreshClaims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	return &claims.Code, nil
}
