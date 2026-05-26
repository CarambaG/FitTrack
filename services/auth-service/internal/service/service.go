package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	fitjwt "fittrack/pkg/jwt"
	"fittrack/services/auth-service/internal/config"
	"fittrack/services/auth-service/internal/model"
	"fittrack/services/auth-service/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidInput       = errors.New("invalid input")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type Service struct {
	repo *repository.Repository
	cfg  config.Config
}

func New(repo *repository.Repository, cfg config.Config) *Service {
	return &Service{repo: repo, cfg: cfg}
}

func (s *Service) Register(ctx context.Context, req model.RegisterRequest) (*model.AuthResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	name := strings.TrimSpace(req.Name)
	if email == "" || !strings.Contains(email, "@") || len(req.Password) < 6 || name == "" {
		return nil, ErrInvalidInput
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	user, err := s.repo.CreateUser(ctx, model.User{Email: email, PasswordHash: string(hash), Name: name, Role: "user"})
	if err != nil {
		return nil, err
	}
	return s.tokens(ctx, user.ID, user.Role)
}

func (s *Service) Login(ctx context.Context, req model.LoginRequest) (*model.AuthResponse, error) {
	user, err := s.repo.FindByEmail(ctx, strings.ToLower(strings.TrimSpace(req.Email)))
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}
	return s.tokens(ctx, user.ID, user.Role)
}

func (s *Service) ValidateToken(ctx context.Context, accessToken string) (int64, string, error) {
	claims, err := fitjwt.Parse(accessToken, s.cfg.JWTSecret)
	if err != nil {
		return 0, "", err
	}
	return claims.UserID, claims.Role, nil
}

func (s *Service) tokens(ctx context.Context, userID int64, role string) (*model.AuthResponse, error) {
	access, err := fitjwt.Generate(userID, role, s.cfg.JWTSecret, s.cfg.AccessTTL)
	if err != nil {
		return nil, err
	}
	refresh, err := randomToken()
	if err != nil {
		return nil, err
	}
	if err := s.repo.SaveSession(ctx, userID, refresh, time.Now().Add(s.cfg.RefreshTTL)); err != nil {
		return nil, err
	}
	return &model.AuthResponse{AccessToken: access, RefreshToken: refresh, TokenType: "Bearer"}, nil
}

func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
