package routes

import (
	"github.com/abdqadirmasuba/elitefixers-go/config"
	admincontrollers "github.com/abdqadirmasuba/elitefixers-go/internal/controllers/adminControllers"
	"github.com/abdqadirmasuba/elitefixers-go/internal/middleware"
	"github.com/abdqadirmasuba/elitefixers-go/pkg/database"
	"github.com/gin-gonic/gin"
)

func SetupAdminRoutes(router *gin.Engine, db *database.Database, cfg *config.Config) {
	// Initialize admin controllers
	authController := admincontrollers.NewAuthController(db, cfg)
	usersController := admincontrollers.NewUsersController(db, cfg)

	// Admin routes (require admin role)
	admin := router.Group("/admin")
	{
		// Auth routes
		admin.POST("/register", authController.Register)
		admin.POST("/login", authController.Login)

	}
	admin.Use(middleware.AuthMiddleware(cfg))
	// admin.Use(middleware.RoleMiddleware("admin"))

	// Protected admin routes
	protectedAdmin := admin
	protectedAdmin.Use(middleware.AuthMiddleware(cfg))
	// protectedAdmin.Use(middleware.RoleMiddleware("admin"))
	{
		// User management routes
		protectedAdmin.GET("/users/clients", usersController.ListClients)
		protectedAdmin.GET("/users/providers", usersController.ListProviders)
		protectedAdmin.GET("/users/:id", usersController.GetUserDetails)

		// Categories and groups

	}
}
