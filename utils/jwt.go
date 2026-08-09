package utils

import (
	"errors"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte("KUNCI_RAHASIA_SUPER_AMAN_123")

func VerifyToken(tokenString string) (jwt.MapClaims, error) {
	tokenString = strings.Replace(tokenString, "Bearer ", "", 1)
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("algoritma token tidak valid")
		}
		return jwtSecret, nil
	})

	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("token tidak valid")
}
