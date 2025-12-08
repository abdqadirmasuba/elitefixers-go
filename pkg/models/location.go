package models

import (
	"time"
)

type Location struct {
	LocationID   string    `json:"location_id"`
	UserID       string    `json:"user_id,omitempty"`
	Address      string    `json:"address"`
	City         string    `json:"city"`
	State        string    `json:"state,omitempty"`
	Country      string    `json:"country"`
	PostalCode   string    `json:"postal_code,omitempty"`
	Latitude     float64   `json:"latitude"`
	Longitude    float64   `json:"longitude"`
	IsPrimary    bool      `json:"is_primary"`
	LocationType string    `json:"location_type"`
	CreatedAt    time.Time `json:"created_at"`
}

type CreateLocationRequest struct {
	Address      string  `json:"address" binding:"required"`
	City         string  `json:"city" binding:"required"`
	State        string  `json:"state,omitempty"`
	Country      string  `json:"country" binding:"required"`
	PostalCode   string  `json:"postal_code,omitempty"`
	Latitude     float64 `json:"latitude" binding:"required"`
	Longitude    float64 `json:"longitude" binding:"required"`
	IsPrimary    bool    `json:"is_primary"`
	LocationType string  `json:"location_type" binding:"required,oneof=home business service_area"`
}

type ServiceArea struct {
	AreaID           string    `json:"area_id"`
	ProviderID       string    `json:"provider_id"`
	LocationID       string    `json:"location_id"`
	CoverageRadiusKm int       `json:"coverage_radius_km,omitempty"`
	AreaName         string    `json:"area_name"`
	CreatedAt        time.Time `json:"created_at"`
}
