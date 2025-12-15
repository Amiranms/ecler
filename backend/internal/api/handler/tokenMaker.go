package handler

import (
	"fmt"
	"strings"
	"time"

	"ecler.com/m/internal/domain"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type tokenManager struct {
	secret string
}

func (tm tokenManager) HashPassword(pswd string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(pswd), bcrypt.DefaultCost)
	return string(hashed), err
}

func NewtokenManager(secret string) tokenManager {
	return tokenManager{secret: secret}
}

func (tm tokenManager) CompareHashAndPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func (tm tokenManager) GenerateAccessTokenWithClaims(ss domain.AuthSession) (string, error) {
	claims := jwt.MapClaims{
		"session_id": ss.ID,
		"user_id":    ss.UserID,
		"exp":        time.Now().Add(time.Hour * 24).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(tm.secret))
}

func (tm tokenManager) ValidataeTokenFromHeader(header string) (*jwt.Token, error) {
	parts := strings.Split(header, " ")

	if len(parts) != 2 || parts[0] != "Bearer" {
		return nil, fmt.Errorf("invalid authorization method")
	}
	tokenString := parts[1]
	secret := tm.secret

	return jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
}

func (tm tokenManager) GetTokenPayload(token *jwt.Token) (jwt.MapClaims, error) {
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("Invalid token claims")
	}
	return claims, nil
}
