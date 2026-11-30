package service

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/jpunique/clare-vogue/backend/pkg/auth/model"
)

type SessionService struct {
	accessSecret  string
	refreshSecret string
	isProduction  bool
}

func NewSessionService(accessSecret, refreshSecret string, isProduction bool) *SessionService {
	return &SessionService{
		accessSecret:  accessSecret,
		refreshSecret: refreshSecret,
		isProduction:  isProduction,
	}
}

// IsProduction reports whether cookies should be issued with production flags.
func (s *SessionService) IsProduction() bool { return s.isProduction }

func (s *SessionService) CreateTokens(userID, username, email string) (*model.SessionTokens, error) {
	now := time.Now()

	accessTokenString, err := s.sign(userID, username, email, now, 15*time.Minute, s.accessSecret)
	if err != nil {
		return nil, fmt.Errorf("failed to sign access token: %w", err)
	}

	refreshTokenString, err := s.sign(userID, username, email, now, 7*24*time.Hour, s.refreshSecret)
	if err != nil {
		return nil, fmt.Errorf("failed to sign refresh token: %w", err)
	}

	return &model.SessionTokens{AccessToken: accessTokenString, RefreshToken: refreshTokenString}, nil
}

func (s *SessionService) sign(userID, username, email string, now time.Time, ttl time.Duration, secret string) (string, error) {
	payload := model.TokenPayload{
		UserID:   userID,
		Username: username,
		Email:    email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, payload).SignedString([]byte(secret))
}

func (s *SessionService) VerifyAccessToken(tokenString string) (*model.TokenPayload, error) {
	return s.verifyToken(tokenString, s.accessSecret)
}

func (s *SessionService) VerifyRefreshToken(tokenString string) (*model.TokenPayload, error) {
	return s.verifyToken(tokenString, s.refreshSecret)
}

func (s *SessionService) verifyToken(tokenString, secret string) (*model.TokenPayload, error) {
	token, err := jwt.ParseWithClaims(tokenString, &model.TokenPayload{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	payload, ok := token.Claims.(*model.TokenPayload)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	return payload, nil
}
