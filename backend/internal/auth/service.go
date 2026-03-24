package auth

import (
	"context"
	"errors"
	"fmt"
	"net/mail"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/2431-messenger/backend/internal/models"
	appjwt "github.com/2431-messenger/backend/pkg/jwt"
)

var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrWeakPassword = errors.New("password must be at least 8 characters")
var ErrInvalidEmail = errors.New("invalid email format")

type Service struct {
	repo      Repository
	jwtSecret string
}

func NewService(repo Repository, jwtSecret string) *Service {
	return &Service{repo: repo, jwtSecret: jwtSecret}
}

type AuthResult struct {
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	User         *models.User `json:"user"`
}

func (s *Service) Register(ctx context.Context, email, password, platform string) (*AuthResult, error) {
	if _, err := mail.ParseAddress(email); err != nil {
		return nil, ErrInvalidEmail
	}
	if len(password) < 8 {
		return nil, ErrWeakPassword
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user, err := s.repo.CreateUser(ctx, email, string(hash))
	if err != nil {
		if errors.Is(err, ErrDuplicateEmail) {
			return nil, ErrDuplicateEmail
		}
		return nil, fmt.Errorf("create user: %w", err)
	}

	device, err := s.repo.CreateDevice(ctx, user.ID, platform)
	if err != nil {
		return nil, fmt.Errorf("create device: %w", err)
	}

	return s.generateTokens(ctx, user, device)
}

func (s *Service) Login(ctx context.Context, email, password, platform string) (*AuthResult, error) {
	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, fmt.Errorf("get user: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	device, err := s.repo.GetDeviceByUserID(ctx, user.ID)
	if err != nil {
		if errors.Is(err, ErrDeviceNotFound) {
			device, err = s.repo.CreateDevice(ctx, user.ID, platform)
			if err != nil {
				return nil, fmt.Errorf("create device: %w", err)
			}
		} else {
			return nil, fmt.Errorf("get device: %w", err)
		}
	}

	return s.generateTokens(ctx, user, device)
}

func (s *Service) Refresh(ctx context.Context, refreshToken string) (string, error) {
	claims, err := appjwt.ValidateToken(s.jwtSecret, refreshToken)
	if err != nil {
		return "", ErrInvalidCredentials
	}

	accessToken, err := appjwt.CreateAccessToken(s.jwtSecret, claims.UserID, claims.DeviceID)
	if err != nil {
		return "", fmt.Errorf("create access token: %w", err)
	}

	return accessToken, nil
}

func (s *Service) Logout(ctx context.Context, deviceID uuid.UUID) error {
	return s.repo.ClearDeviceAuthToken(ctx, deviceID)
}

func (s *Service) generateTokens(ctx context.Context, user *models.User, device *models.Device) (*AuthResult, error) {
	accessToken, err := appjwt.CreateAccessToken(s.jwtSecret, user.ID, device.ID)
	if err != nil {
		return nil, fmt.Errorf("create access token: %w", err)
	}

	refreshToken, err := appjwt.CreateRefreshToken(s.jwtSecret, user.ID, device.ID)
	if err != nil {
		return nil, fmt.Errorf("create refresh token: %w", err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(refreshToken), 10)
	if err != nil {
		return nil, fmt.Errorf("hash refresh token: %w", err)
	}

	if err := s.repo.UpdateDeviceAuthToken(ctx, device.ID, string(hash)); err != nil {
		return nil, fmt.Errorf("store refresh token: %w", err)
	}

	return &AuthResult{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         user,
	}, nil
}
