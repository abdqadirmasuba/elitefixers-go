package clientcontrollers

import (
	"log"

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

// Register handles user registration
func (ac *AuthController) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, 400, "Invalid request payload")
		return
	}

	// Check if user already exists
	existingUser, err := ac.db.GetUserByEmail(c.Request.Context(), req.Email)
	if err == nil && existingUser.UserID != (pgtype.UUID{}) {
		utils.ErrorResponse(c, 409, "User already exists with this email")
		return
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		utils.ErrorResponse(c, 500, "Failed to process password")
		return
	}

	// Create user
	userParams := sqlc.CreateUserParams{
		Email:        req.Email,
		Phone:        pgtype.Text{String: req.Phone, Valid: req.Phone != ""},
		PasswordHash: string(hashedPassword),
		Role:         sqlc.RoleEnum("client"),
		FirstName:    pgtype.Text{String: req.FirstName, Valid: req.FirstName != ""},
		LastName:     pgtype.Text{String: req.LastName, Valid: req.LastName != ""},
	}

	user, err := ac.db.CreateUser(c.Request.Context(), userParams)
	if err != nil {
		log.Printf("Error creating user: %v", err)
		utils.ErrorResponse(c, 500, "Failed to create user")
		return
	}

	// Create role-specific record

	_, err = ac.db.CreateClient(c.Request.Context(), sqlc.CreateClientParams{
		ClientID: user.UserID,
		PreferredContactMethod: sqlc.NullContactMethodEnum{
			ContactMethodEnum: sqlc.ContactMethodEnumChat,
			Valid:             true,
		},
	})

	if err != nil {
		utils.ErrorResponse(c, 500, "Failed to create user profile")
		return
	}

	// Generate JWT token
	token, err := utils.GenerateToken(user.UserID.String(), user.Email, string(user.Role), ac.cfg)
	if err != nil {
		utils.ErrorResponse(c, 500, "Failed to generate token")
		return
	}

	utils.SuccessResponse(c, 201, "User registered successfully", models.AuthResponse{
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

// Login handles user login
func (ac *AuthController) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, 400, "Invalid request payload")
		return
	}

	user, err := ac.db.GetUserByEmail(c.Request.Context(), req.Email)
	if err != nil {
		utils.ErrorResponse(c, 401, "Invalid email or password")
		return
	}

	// Check password
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
	if err != nil {
		utils.ErrorResponse(c, 401, "Invalid email or password")
		return
	}

	// Generate JWT token
	token, err := utils.GenerateToken(user.UserID.String(), user.Email, string(user.Role), ac.cfg)
	if err != nil {
		utils.ErrorResponse(c, 500, "Failed to generate token")
		return
	}

	utils.SuccessResponse(c, 200, "Login successful", models.AuthResponse{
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

// GetProfile returns current user profile
func (ac *AuthController) GetProfile(c *gin.Context) {
	userID := c.MustGet("user_id").(pgtype.UUID)
	userRole := c.MustGet("user_role").(string)

	if userRole == "client" {
		client, err := ac.db.GetClientWithUser(c.Request.Context(), userID)
		if err != nil {
			utils.ErrorResponse(c, 404, "Client profile not found")
			return
		}
		utils.SuccessResponse(c, 200, "Profile retrieved", client)
		return
	}

	provider, err := ac.db.GetProviderWithUser(c.Request.Context(), userID)
	if err != nil {
		utils.ErrorResponse(c, 404, "Provider profile not found")
		return
	}
	utils.SuccessResponse(c, 200, "Profile retrieved", provider)
}
