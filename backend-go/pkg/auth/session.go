package auth

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type TokenPayload struct {
	UserID   string `json:"userId"`
	Username string `json:"username"`
	Email    string `json:"email"`
	jwt.RegisteredClaims
}

type SessionTokens struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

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

func (s *SessionService) CreateTokens(userID, username, email string) (*SessionTokens, error) {
	now := time.Now()

	accessPayload := TokenPayload{
		UserID:   userID,
		Username: username,
		Email:    email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessPayload)
	accessTokenString, err := accessToken.SignedString([]byte(s.accessSecret))
	if err != nil {
		return nil, fmt.Errorf("failed to sign access token: %w", err)
	}

	refreshPayload := TokenPayload{
		UserID:   userID,
		Username: username,
		Email:    email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(7 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshPayload)
	refreshTokenString, err := refreshToken.SignedString([]byte(s.refreshSecret))
	if err != nil {
		return nil, fmt.Errorf("failed to sign refresh token: %w", err)
	}

	return &SessionTokens{
		AccessToken:  accessTokenString,
		RefreshToken: refreshTokenString,
	}, nil
}

func (s *SessionService) SetTokenCookies(c *gin.Context, tokens *SessionTokens) {
	sameSite := "Lax"
	if s.isProduction {
		sameSite = "Strict"
	}

	c.SetCookie("accessToken", tokens.AccessToken,
		15*60, "/", "", s.isProduction, true)

	c.SetCookie("refreshToken", tokens.RefreshToken,
		7*24*60*60, "/", "", s.isProduction, true)

	// Set SameSite attribute via Set-Cookie header
	for _, cookie := range c.Request.Cookies() {
		if cookie.Name == "accessToken" || cookie.Name == "refreshToken" {
			c.SetCookie(cookie.Name, cookie.Value, cookie.MaxAge, cookie.Path,
				cookie.Domain, cookie.Secure, cookie.HttpOnly)
		}
	}

	// Add SameSite to response headers
	setCookieHeader := c.Writer.Header().Get("Set-Cookie")
	if setCookieHeader != "" {
		setCookieHeader += "; SameSite=" + sameSite
		c.Writer.Header().Set("Set-Cookie", setCookieHeader)
	}
}

func (s *SessionService) ClearTokenCookies(c *gin.Context) {
	c.SetCookie("accessToken", "", -1, "/", "", false, true)
	c.SetCookie("refreshToken", "", -1, "/", "", false, true)
}

func (s *SessionService) VerifyAccessToken(tokenString string) (*TokenPayload, error) {
	return s.verifyToken(tokenString, s.accessSecret)
}

func (s *SessionService) VerifyRefreshToken(tokenString string) (*TokenPayload, error) {
	return s.verifyToken(tokenString, s.refreshSecret)
}

func (s *SessionService) verifyToken(tokenString, secret string) (*TokenPayload, error) {
	token, err := jwt.ParseWithClaims(tokenString, &TokenPayload{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(secret), nil
	})

	if err != nil {
		return nil, err
	}

	payload, ok := token.Claims.(*TokenPayload)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	return payload, nil
}
