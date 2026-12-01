package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jpunique/clare-vogue/backend/pkg/auth/model"
)

func setTokenCookies(c *gin.Context, tokens *model.SessionTokens, isProduction bool) {
	sameSite := http.SameSiteLaxMode
	if isProduction {
		sameSite = http.SameSiteStrictMode
	}
	secure := isProduction
	http.SetCookie(c.Writer, &http.Cookie{
		Name: "accessToken", Value: tokens.AccessToken, Path: "/", HttpOnly: true,
		Secure: secure, SameSite: sameSite, MaxAge: 15 * 60,
	})
	http.SetCookie(c.Writer, &http.Cookie{
		Name: "refreshToken", Value: tokens.RefreshToken, Path: "/", HttpOnly: true,
		Secure: secure, SameSite: sameSite, MaxAge: 7 * 24 * 60 * 60,
	})
}

func clearTokenCookies(c *gin.Context, isProduction bool) {
	secure := isProduction
	for _, name := range []string{"accessToken", "refreshToken"} {
		http.SetCookie(c.Writer, &http.Cookie{
			Name: name, Value: "", Path: "/", HttpOnly: true, Secure: secure,
			SameSite: http.SameSiteLaxMode, MaxAge: -1, Expires: time.Unix(1, 0),
		})
	}
}
