package utils

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var secretKey = "12345678"

func GenerateToken(email, username string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"email":    email,
		"username": username,
		"exp":      time.Now().Add(2 * time.Hour).Unix(),
	})
	return token.SignedString([]byte(secretKey))
}

func TokenVerification(token string) (interface{}, error) {
	parsedtoken, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
		_, ok := token.Method.(*jwt.SigningMethodHMAC)
		if !ok {
			return nil, errors.New("Not authorized")
		}
		return []byte(secretKey), nil
	})
	if err != nil {
		return 0, nil
	}
	if !parsedtoken.Valid {
		return 0, nil
	}

	claims, ok := parsedtoken.Claims.(jwt.MapClaims)
	if !ok {
		return 0, errors.New("Invalid token claims")
	}
	//email := claims["email"].(string)
	username := claims["username"].(string)
	return username, nil
}
