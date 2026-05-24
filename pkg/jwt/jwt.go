package jwt

import (
	"context"
	"errors"
	"time"

	golangjwt "github.com/golang-jwt/jwt/v5"
)

type contextKey string

const (
	UserIDKey contextKey = "user_id"
	RoleKey   contextKey = "role"
)

type Claims struct {
	UserID int64  `json:"user_id"`
	Role   string `json:"role"`
	golangjwt.RegisteredClaims
}

func Generate(userID int64, role string, secret string, ttl time.Duration) (string, error) {
	claims := Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: golangjwt.RegisteredClaims{
			ExpiresAt: golangjwt.NewNumericDate(time.Now().Add(ttl)),
			IssuedAt:  golangjwt.NewNumericDate(time.Now()),
		},
	}

	return golangjwt.NewWithClaims(golangjwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

func Parse(tokenValue string, secret string) (*Claims, error) {
	token, err := golangjwt.ParseWithClaims(tokenValue, &Claims{}, func(token *golangjwt.Token) (any, error) {
		if token.Method != golangjwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}

func WithUser(ctx context.Context, userID int64, role string) context.Context {
	ctx = context.WithValue(ctx, UserIDKey, userID)
	return context.WithValue(ctx, RoleKey, role)
}

func UserID(ctx context.Context) (int64, bool) {
	value, ok := ctx.Value(UserIDKey).(int64)
	return value, ok
}

func Role(ctx context.Context) (string, bool) {
	value, ok := ctx.Value(RoleKey).(string)
	return value, ok
}
