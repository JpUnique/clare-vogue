package server

import (
	"github.com/gin-gonic/gin"

	"github.com/jpunique/clare-vogue/backend/pkg/database"

	authhandler "github.com/jpunique/clare-vogue/backend/pkg/auth/handler"
	authrepo "github.com/jpunique/clare-vogue/backend/pkg/auth/repository"
	authservice "github.com/jpunique/clare-vogue/backend/pkg/auth/service"
	custhandler "github.com/jpunique/clare-vogue/backend/pkg/customers/handler"
	custrepo "github.com/jpunique/clare-vogue/backend/pkg/customers/repository"
	custservice "github.com/jpunique/clare-vogue/backend/pkg/customers/service"
	garmentshandler "github.com/jpunique/clare-vogue/backend/pkg/garments/handler"
	garmentsrepo "github.com/jpunique/clare-vogue/backend/pkg/garments/repository"
	garmentssvc "github.com/jpunique/clare-vogue/backend/pkg/garments/service"
	healthhandler "github.com/jpunique/clare-vogue/backend/pkg/health/handler"
	healthrepo "github.com/jpunique/clare-vogue/backend/pkg/health/repository"
	healthservice "github.com/jpunique/clare-vogue/backend/pkg/health/service"
	mediahandler "github.com/jpunique/clare-vogue/backend/pkg/media/handler"
	mediarepo "github.com/jpunique/clare-vogue/backend/pkg/media/repository"
	mediaservice "github.com/jpunique/clare-vogue/backend/pkg/media/service"
	mediastorage "github.com/jpunique/clare-vogue/backend/pkg/media/storage"
	ordershandler "github.com/jpunique/clare-vogue/backend/pkg/orders/handler"
	ordersrepo "github.com/jpunique/clare-vogue/backend/pkg/orders/repository"
	ordersservice "github.com/jpunique/clare-vogue/backend/pkg/orders/service"
	paymentshandler "github.com/jpunique/clare-vogue/backend/pkg/payments/handler"
	paymentsrepo "github.com/jpunique/clare-vogue/backend/pkg/payments/repository"
	paymentsservice "github.com/jpunique/clare-vogue/backend/pkg/payments/service"
	workroomhandler "github.com/jpunique/clare-vogue/backend/pkg/workroom/handler"
	workroomrepo "github.com/jpunique/clare-vogue/backend/pkg/workroom/repository"
	workroomservice "github.com/jpunique/clare-vogue/backend/pkg/workroom/service"
)

func registerPublicRoutes(engine *gin.Engine, db *database.DB, sessions *authservice.SessionService) {
	authhandler.RegisterRoutes(engine, authhandler.New(authservice.New(authrepo.New(db)), sessions))
	healthhandler.RegisterRoutes(engine, healthhandler.New(healthservice.New(healthrepo.New(db))))
}

func registerProtectedRoutes(g *gin.RouterGroup, db *database.DB) {
	custhandler.RegisterRoutes(g.Group("/customers"), custhandler.New(custservice.New(custrepo.New(db))))
	ordershandler.RegisterRoutes(g, ordershandler.New(ordersservice.New(ordersrepo.New(db))))
	workroomhandler.RegisterRoutes(g, workroomhandler.New(workroomservice.New(workroomrepo.New(db))))
	garmentshandler.RegisterRoutes(g, garmentshandler.NewHandler(garmentssvc.NewService(garmentsrepo.New(db))))
	paymentshandler.RegisterRoutes(g, paymentshandler.New(paymentsservice.New(paymentsrepo.New(db))))
	mediahandler.RegisterRoutes(g, mediahandler.New(mediaservice.New(mediarepo.New(db), mediastorage.New())))
}
