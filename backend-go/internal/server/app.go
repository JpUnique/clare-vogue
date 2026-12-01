package server

import (
	"github.com/gin-gonic/gin"

	"github.com/jpunique/clare-vogue/backend/pkg/common"
	"github.com/jpunique/clare-vogue/backend/pkg/config"
	"github.com/jpunique/clare-vogue/backend/pkg/database"

	authrepo "github.com/jpunique/clare-vogue/backend/pkg/auth/repository"
	authservice "github.com/jpunique/clare-vogue/backend/pkg/auth/service"
)

// newEngine creates and configures a new Gin engine with all routes and middleware.
func newEngine(cfg *config.Config, db *database.DB, sessionService *authservice.SessionService) *gin.Engine {
	engine := gin.New()

	common.SetupCORS(engine, cfg.CORSOrigins)
	engine.Use(common.LoggingMiddleware())
	engine.Use(gin.Recovery())

	engine.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	registerPublicRoutes(engine, db, sessionService)

	protected := engine.Group("/api/v1")
	protected.Use(newAuthMiddleware(sessionService, authservice.New(authrepo.New(db))))
	registerProtectedRoutes(protected, db)

	return engine
}
