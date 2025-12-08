package models

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type User struct {
	UserID     pgtype.UUID `json:"user_id"`
	Email      string      `json:"email"`
	Phone      string      `json:"phone,omitempty"`
	Role       string      `json:"role"`
	FirstName  string      `json:"first_name,omitempty"`
	LastName   string      `json:"last_name,omitempty"`
	AvatarURL  string      `json:"avatar_url,omitempty"`
	IsVerified bool        `json:"is_verified"`
	IsActive   bool        `json:"is_active"`
	CreatedAt  time.Time   `json:"created_at"`
	UpdatedAt  time.Time   `json:"updated_at,omitempty"`
}

type Client struct {
	ClientID               string    `json:"client_id"`
	DefaultLocationID      string    `json:"default_location_id,omitempty"`
	PreferredContactMethod string    `json:"preferred_contact_method,omitempty"`
	CreatedAt              time.Time `json:"created_at"`
}

type Provider struct {
	ProviderID          string    `json:"provider_id"`
	BusinessName        string    `json:"business_name,omitempty"`
	BusinessDescription string    `json:"business_description,omitempty"`
	YearsOfExperience   int       `json:"years_of_experience,omitempty"`
	IsIndividual        bool      `json:"is_individual"`
	TeamSize            int       `json:"team_size,omitempty"`
	IsVerified          bool      `json:"is_verified"`
	VerificationStatus  string    `json:"verification_status"`
	AverageRating       float64   `json:"average_rating"`
	TotalReviews        int       `json:"total_reviews"`
	CreatedAt           time.Time `json:"created_at"`
}

// Auth related models
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type RegisterRequest struct {
	Email     string `json:"email" binding:"required,email"`
	Password  string `json:"password" binding:"required,min=6"`
	FirstName string `json:"first_name" binding:"required"`
	LastName  string `json:"last_name" binding:"required"`
	Phone     string `json:"phone,omitempty"`
}

type AuthResponse struct {
	User         *User  `json:"user"`
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token,omitempty"`
}
