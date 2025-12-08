package admincontrollers

import (
	"github.com/abdqadirmasuba/elitefixers-go/config"
	"github.com/abdqadirmasuba/elitefixers-go/db/sqlc"
	"github.com/abdqadirmasuba/elitefixers-go/pkg/database"
	"github.com/abdqadirmasuba/elitefixers-go/pkg/utils"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type UsersController struct {
	db  *database.Database
	cfg *config.Config
}

func NewUsersController(db *database.Database, cfg *config.Config) *UsersController {
	return &UsersController{db: db, cfg: cfg}
}

func (uc *UsersController) ListClients(ctx *gin.Context) {
	users, err := uc.db.ListUsersByRole(ctx.Request.Context(), sqlc.ListUsersByRoleParams{
		Role:   sqlc.RoleEnum("client"),
		Limit:  100,
		Offset: 0,
	})
	if err != nil {
		utils.ErrorResponse(ctx, 500, "Failed to retrieve users")
		return
	}
	utils.SuccessResponse(ctx, 200, "Users retrieved successfully", users)
}

func (uc *UsersController) ListProviders(ctx *gin.Context) {
	users, err := uc.db.ListUsersByRole(ctx.Request.Context(), sqlc.ListUsersByRoleParams{
		Role:   sqlc.RoleEnum("provider"),
		Limit:  100,
		Offset: 0,
	})
	if err != nil {
		utils.ErrorResponse(ctx, 500, "Failed to retrieve users")
		return
	}
	utils.SuccessResponse(ctx, 200, "Users retrieved successfully", users)
}

func (uc *UsersController) GetUserDetails(ctx *gin.Context) {
	userID := ctx.Param("id")

	parsedID, err := uuid.Parse(userID)
	if err != nil {
		utils.ErrorResponse(ctx, 400, "Invalid user ID format")
		return
	}

	pgUUID := pgtype.UUID{Bytes: parsedID, Valid: true}
	user, err := uc.db.GetUser(ctx.Request.Context(), pgUUID)
	if err != nil {
		utils.ErrorResponse(ctx, 500, "Failed to retrieve user")
		return
	}
	utils.SuccessResponse(ctx, 200, "User retrieved successfully", user)
}
