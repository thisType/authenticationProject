package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type CustomClaims struct {
	jwt.RegisteredClaims
	Role string `json:"role"`
}

func CreateToken(secret string, userId string, userRole string) (string, error) {
	now := time.Now().UTC()
	expiry := now.Add(time.Hour * 24)
	claims := CustomClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "intensep",
			Audience:  jwt.ClaimStrings{"intensep-users"},
			Subject:   userId,
			ID:        userId,
			ExpiresAt: jwt.NewNumericDate(expiry),
			IssuedAt:  jwt.NewNumericDate(now),
		},
		Role: userRole,
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString([]byte(secret))
	if err != nil {
		return "", fmt.Errorf("Failed to sign JWT: %w", err)
	}
	return signed, nil
}

func ParseToken(secret string, tkn string) (CustomClaims, error) {
	var claims CustomClaims
	token, err := jwt.ParseWithClaims(tkn, &claims, func(t *jwt.Token) (interface{}, error) {
		if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithAudience("intensep-users"),
		jwt.WithIssuer("intensep"),
		jwt.WithLeeway(time.Second*30))
	if err != nil {
		return CustomClaims{}, err
	}
	if !token.Valid {
		return CustomClaims{}, errors.New("invalid token")
	}
	return claims, nil
}
