package admincontrollers

import (
	"github.com/abdqadirmasuba/elitefixers-go/config"
	"github.com/abdqadirmasuba/elitefixers-go/db/sqlc"
	"github.com/abdqadirmasuba/elitefixers-go/pkg/database"
	"github.com/abdqadirmasuba/elitefixers-go/pkg/models"
	"github.com/abdqadirmasuba/elitefixers-go/pkg/utils"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/crypto/bcrypt"
)

type AuthController struct {
	db  *database.Database
	cfg *config.Config
}

func NewAuthController(db *database.Database, cfg *config.Config) *AuthController {
	return &AuthController{db: db, cfg: cfg}
}

func (ac *AuthController) Register(ctx *gin.Context) {
	var req models.RegisterRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(400, gin.H{"error": "Invalid request payload"})
		return
	}
	// check if user already exists
	existing, err := ac.db.GetUserByEmail(ctx.Request.Context(), req.Email)
	if err == nil && existing.UserID != (pgtype.UUID{}) {
		utils.ErrorResponse(ctx, 409, "User already exists with this email")
		return
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		utils.ErrorResponse(ctx, 500, "Failed to process password")
		return
	}
	role := "admin"

	// Create user
	userParams := sqlc.CreateUserParams{
		Email:        req.Email,
		Phone:        pgtype.Text{String: req.Phone, Valid: req.Phone != ""},
		PasswordHash: string(hashedPassword),
		Role:         sqlc.RoleEnum(role),
		FirstName:    pgtype.Text{String: req.FirstName, Valid: req.FirstName != ""},
		LastName:     pgtype.Text{String: req.LastName, Valid: req.LastName != ""},
	}
	admin, err := ac.db.CreateUser(ctx.Request.Context(), userParams)
	if err != nil {
		utils.ErrorResponse(ctx, 500, "Failed to create user")
		return
	}

	// Generate JWT token
	token, err := utils.GenerateToken(admin.UserID.String(), admin.Email, string(admin.Role), ac.cfg)
	if err != nil {
		utils.ErrorResponse(ctx, 500, "Failed to generate token")
		return
	}

	utils.SuccessResponse(ctx, 201, "User registered successfully", models.AuthResponse{
		User: &models.User{
			UserID:    admin.UserID,
			Email:     admin.Email,
			Role:      string(admin.Role),
			FirstName: admin.FirstName.String,
			LastName:  admin.LastName.String,
			CreatedAt: admin.CreatedAt.Time,
		},
		Token: token,
	})

}

func (ac *AuthController) Login(ctx *gin.Context) {
	var req models.LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(ctx, 400, "Invalid request payload")
		return
	}
	user, err := ac.db.GetUserByEmail(ctx.Request.Context(), req.Email)
	if err != nil || user.UserID == (pgtype.UUID{}) {
		utils.ErrorResponse(ctx, 401, "Invalid email or password")
		return
	}
	// Check password
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
	if err != nil {
		utils.ErrorResponse(ctx, 401, "Invalid email or password")
		return
	}
	if user.Role != sqlc.RoleEnum("admin") {
		utils.ErrorResponse(ctx, 403, "Access denied: Admins only")
		return
	}

	// Generate JWT token
	token, err := utils.GenerateToken(user.UserID.String(), user.Email, string(user.Role), ac.cfg)
	if err != nil {
		utils.ErrorResponse(ctx, 500, "Failed to generate token")
		return
	}

	utils.SuccessResponse(ctx, 200, "User logged in successfully", models.AuthResponse{
		User: &models.User{
			UserID:    user.UserID,
			Email:     user.Email,
			Role:      string(user.Role),
			FirstName: user.FirstName.String,
			LastName:  user.LastName.String,
			CreatedAt: user.CreatedAt.Time,
		},
		Token: token,
	})
}
