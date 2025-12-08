package routes

import (
	"github.com/abdqadirmasuba/elitefixers-go/config"
	"github.com/abdqadirmasuba/elitefixers-go/pkg/database"
	"github.com/gin-gonic/gin"
)

func SetupProvidersRoutes(router *gin.Engine, db *database.Database, cfg *config.Config) {
	// Initialize controllers

	// Provider routes (require provider role)
	// providers := router.Group("/provider")
	{
		// Add provider routes here
	}

}
