package models

import (
	"time"
)

type ServiceRequest struct {
	RequestID      string    `json:"request_id"`
	ClientID       string    `json:"client_id"`
	CategoryID     string    `json:"category_id"`
	Title          string    `json:"title"`
	Description    string    `json:"description"`
	LocationID     string    `json:"location_id"`
	Urgency        string    `json:"urgency"`
	PreferredDate  string    `json:"preferred_date,omitempty"`
	PreferredTime  string    `json:"preferred_time,omitempty"`
	BudgetMin      float64   `json:"budget_min,omitempty"`
	BudgetMax      float64   `json:"budget_max,omitempty"`
	BiddingEndTime time.Time `json:"bidding_end_time"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type CreateServiceRequest struct {
	CategoryID     string  `json:"category_id" binding:"required"`
	Title          string  `json:"title" binding:"required"`
	Description    string  `json:"description" binding:"required"`
	LocationID     string  `json:"location_id" binding:"required"`
	Urgency        string  `json:"urgency" binding:"oneof=low medium high emergency"`
	PreferredDate  string  `json:"preferred_date,omitempty"`
	PreferredTime  string  `json:"preferred_time,omitempty"`
	BudgetMin      float64 `json:"budget_min,omitempty"`
	BudgetMax      float64 `json:"budget_max,omitempty"`
	BiddingEndTime string  `json:"bidding_end_time" binding:"required"`
}

type Bid struct {
	BidID                   string    `json:"bid_id"`
	RequestID               string    `json:"request_id"`
	ProviderID              string    `json:"provider_id"`
	Amount                  float64   `json:"amount"`
	ProposalText            string    `json:"proposal_text"`
	EstimatedHours          int       `json:"estimated_hours,omitempty"`
	EstimatedCompletionDays int       `json:"estimated_completion_days,omitempty"`
	BidStatus               string    `json:"bid_status"`
	CreatedAt               time.Time `json:"created_at"`
	UpdatedAt               time.Time `json:"updated_at"`
}

type CreateBidRequest struct {
	RequestID               string  `json:"request_id" binding:"required"`
	Amount                  float64 `json:"amount" binding:"required"`
	ProposalText            string  `json:"proposal_text" binding:"required"`
	EstimatedHours          int     `json:"estimated_hours,omitempty"`
	EstimatedCompletionDays int     `json:"estimated_completion_days,omitempty"`
}

type SearchRequestsParams struct {
	Latitude   float64 `form:"lat" binding:"required"`
	Longitude  float64 `form:"lng" binding:"required"`
	CategoryID string  `form:"category_id"`
	Radius     float64 `form:"radius"` // in meters
	Search     string  `form:"search"`
	SortBy     string  `form:"sort_by"`
	Page       int     `form:"page,default=1"`
	Limit      int     `form:"limit,default=20"`
}
