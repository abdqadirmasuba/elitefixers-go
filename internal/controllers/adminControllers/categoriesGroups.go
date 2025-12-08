package admincontrollers

import (
	"github.com/abdqadirmasuba/elitefixers-go/config"
	"github.com/abdqadirmasuba/elitefixers-go/db/sqlc"
	"github.com/abdqadirmasuba/elitefixers-go/pkg/database"
	"github.com/abdqadirmasuba/elitefixers-go/pkg/utils"
	"github.com/gin-gonic/gin"
)

type CategoriesGroupsController struct {
	db  *database.Database
	cfg *config.Config
}

func NewCategoriesGroupsController(db *database.Database, cfg *config.Config) *CategoriesGroupsController {
	return &CategoriesGroupsController{db: db, cfg: cfg}
}

// Categories adding modfying and grouping

func (uc *UsersController) AddCategory(ctx *gin.Context) {
	var category sqlc.CreateCategoryParams
	if err := ctx.ShouldBindJSON(&category); err != nil {
		utils.ErrorResponse(ctx, 400, "Invalid request payload")
		return
	}
	newCategory, err := uc.db.CreateCategory(ctx.Request.Context(), category)
	if err != nil {
		utils.ErrorResponse(ctx, 500, "Failed to create category")
		return
	}
	utils.SuccessResponse(ctx, 201, "Category created successfully", newCategory)
}

func (uc *UsersController) ListCategories(ctx *gin.Context) {
	categories, err := uc.db.GetCategories(ctx.Request.Context())
	if err != nil {
		utils.ErrorResponse(ctx, 500, "Failed to retrieve categories")
		return
	}
	utils.SuccessResponse(ctx, 200, "Categories retrieved successfully", categories)
}
