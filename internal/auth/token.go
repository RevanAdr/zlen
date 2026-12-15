package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type TokenManager struct {
	key []byte
}

func NewTokenManager(key []byte) *TokenManager {
	return &TokenManager{key: key}
}

type Claims struct {
	jwt.RegisteredClaims
}

func (t *TokenManager) Issue(id string) (string, error) {
	claims := &Claims{
		Subject:   id,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token, err := tok.SignedString(t.key)
	if err != nil {
		return "", err
	}

	return token, nil
}
