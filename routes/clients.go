package routes

import (
	"github.com/abdqadirmasuba/elitefixers-go/config"
	"github.com/abdqadirmasuba/elitefixers-go/pkg/database"
	"github.com/gin-gonic/gin"
)

func SetupClientsRoutes(router *gin.Engine, db *database.Database, cfg *config.Config) {
	// Initialize controllers

	// Client routes (require client role)
	// clients := router.Group("/client")

	{
		// Add client routes here
	}

}
