package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/jpunique/clare-vogue/backend/pkg/auth/model"
)

func setTokenCookies(c *gin.Context, tokens *model.SessionTokens, isProduction bool) {
	sameSite := "Lax"
	if isProduction {
		sameSite = "Strict"
	}

	c.SetCookie("accessToken", tokens.AccessToken,
		15*60, "/", "", isProduction, true)

	c.SetCookie("refreshToken", tokens.RefreshToken,
		7*24*60*60, "/", "", isProduction, true)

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

func clearTokenCookies(c *gin.Context) {
	c.SetCookie("accessToken", "", -1, "/", "", false, true)
	c.SetCookie("refreshToken", "", -1, "/", "", false, true)
}
