package utils

import (
	"h3-travel/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateToken(userID uint, role string) (string, error) {
	claims := jwt.MapClaims{"user_id": userID, "role": role, "exp": time.Now().Add(time.Hour * time.Duration(config.TokenExpHours)).Unix()}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString([]byte(config.JWTSecret))
}

func ParseToken(tokenStr string) (int, string, error) {
	tok, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) { return []byte(config.JWTSecret), nil })
	if err != nil || !tok.Valid {
		return 0, "", err
	}
	claims := tok.Claims.(jwt.MapClaims)
	uid := int(claims["user_id"].(float64))
	role := claims["role"].(string)
	return uid, role, nil
}
