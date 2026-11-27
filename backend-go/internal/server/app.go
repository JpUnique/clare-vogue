package server

import (
	"github.com/gin-gonic/gin"

	"github.com/jpunique/clare-vogue/backend/pkg/auth"
	"github.com/jpunique/clare-vogue/backend/pkg/common"
	"github.com/jpunique/clare-vogue/backend/pkg/config"
	"github.com/jpunique/clare-vogue/backend/pkg/customers"
	"github.com/jpunique/clare-vogue/backend/pkg/database"
	"github.com/jpunique/clare-vogue/backend/pkg/media"
	"github.com/jpunique/clare-vogue/backend/pkg/orders"
	"github.com/jpunique/clare-vogue/backend/pkg/workroom"
)

// newEngine creates and configures a new Gin engine with all routes and middleware.
func newEngine(cfg *config.Config, db *database.DB, sessionService *auth.SessionService) *gin.Engine {
	engine := gin.New()

	// Setup CORS middleware first
	common.SetupCORS(engine, cfg.CORSOrigins)

	// Setup logging middleware
	engine.Use(common.LoggingMiddleware())

	// Use recovery middleware
	engine.Use(gin.Recovery())

	// Health check endpoint - simple and fast (public)
	engine.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Register auth routes (public)
	authService := auth.NewAuthService(db)
	authHandler := auth.NewHandler(authService, sessionService)
	auth.RegisterRoutes(engine, authHandler)

	// Setup auth middleware for protected routes
	authMiddleware := newAuthMiddleware(sessionService, db)

	// Register customers routes (protected)
	customersService := customers.NewService(db)
	customersHandler := customers.NewHandler(customersService)
	customersGroup := engine.Group("/api/v1/customers")
	customersGroup.Use(authMiddleware)
	{
		customersGroup.POST("", customersHandler.CreateCustomer)
		customersGroup.GET("", customersHandler.ListCustomers)
		customersGroup.GET("/:customerId", customersHandler.GetCustomer)
		customersGroup.PATCH("/:customerId", customersHandler.UpdateCustomer)
		customersGroup.POST("/:customerId/archive", customersHandler.ArchiveCustomer)
		customersGroup.POST("/:customerId/restore", customersHandler.RestoreCustomer)
	}

	// Register orders routes (protected)
	ordersService := orders.NewService(db)
	ordersHandler := orders.NewHandler(ordersService)
	ordersGroup := engine.Group("/api/v1/orders")
	ordersGroup.Use(authMiddleware)
	{
		ordersGroup.POST("", ordersHandler.CreateOrder)
		ordersGroup.GET("", ordersHandler.ListOrders)
		ordersGroup.GET("/:orderId", ordersHandler.GetOrder)
	}

	// Register workroom routes (protected)
	workroomService := workroom.NewService(db)
	workroomHandler := workroom.NewHandler(workroomService)
	workroomGroup := engine.Group("/api/v1")
	workroomGroup.Use(authMiddleware)
	{
		workroomGroup.POST("/purchase-items", workroomHandler.CreatePurchaseItem)
		workroomGroup.GET("/purchase-items", workroomHandler.ListPurchaseItems)
		workroomGroup.GET("/purchase-items/:itemId", workroomHandler.GetPurchaseItem)
		workroomGroup.PATCH("/purchase-items/:itemId", workroomHandler.UpdatePurchaseItem)
		workroomGroup.DELETE("/purchase-items/:itemId", workroomHandler.DeletePurchaseItem)
	}

	// Register media routes (protected)
	mediaService := media.NewService(db)
	mediaHandler := media.NewHandler(mediaService)
	mediaGroup := engine.Group("/api/v1/media")
	mediaGroup.Use(authMiddleware)
	{
		mediaGroup.POST("/upload", mediaHandler.UploadMedia)
		mediaGroup.GET("/:mediaId/url", mediaHandler.GetMediaURL)
		mediaGroup.DELETE("/:mediaId", mediaHandler.DeleteMedia)
	}

	return engine
}
