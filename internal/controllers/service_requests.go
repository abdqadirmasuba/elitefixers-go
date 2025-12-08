package controllers

import (
	// 	"github.com/abdqadirmasuba/elitefixers-go/db/sqlc"
	"github.com/abdqadirmasuba/elitefixers-go/pkg/database"
	// 	"github.com/abdqadirmasuba/elitefixers-go/pkg/models"
	// 	"github.com/abdqadirmasuba/elitefixers-go/pkg/utils"
	// 	"github.com/gin-gonic/gin"
	// 	"github.com/jackc/pgx/v5/pgtype"
)

type ServiceRequestController struct {
	db *database.Database
}

func NewServiceRequestController(db *database.Database) *ServiceRequestController {
	return &ServiceRequestController{db: db}
}

// // CreateServiceRequest creates a new service request
// func (src *ServiceRequestController) CreateServiceRequest(c *gin.Context) {
// 	userID := c.MustGet("user_id").(string)

// 	var req models.CreateServiceRequest
// 	if err := c.ShouldBindJSON(&req); err != nil {
// 		utils.ErrorResponse(c, 400, "Invalid request payload")
// 		return
// 	}

// 	// Get client ID from user ID
// 	client, err := src.db.GetClientWithUser(c.Request.Context(), pgtype.UUID{String: userID, Valid: true})
// 	if err != nil {
// 		utils.ErrorResponse(c, 403, "User is not a client")
// 		return
// 	}

// 	// Parse bidding end time
// 	biddingEndTime, err := time.Parse(time.RFC3339, req.BiddingEndTime)
// 	if err != nil {
// 		utils.ErrorResponse(c, 400, "Invalid bidding end time format")
// 		return
// 	}

// 	params := db.CreateServiceRequestParams{
// 		ClientID:       client.ClientID,
// 		CategoryID:     req.CategoryID,
// 		Title:          req.Title,
// 		Description:    req.Description,
// 		LocationID:     req.LocationID,
// 		Urgency:        db.UrgencyEnum(req.Urgency),
// 		BudgetMin:      utils.ToNullFloat64(req.BudgetMin),
// 		BudgetMax:      utils.ToNullFloat64(req.BudgetMax),
// 		BiddingEndTime: biddingEndTime,
// 	}

// 	if req.PreferredDate != "" {
// 		preferredDate, err := time.Parse("2006-01-02", req.PreferredDate)
// 		if err == nil {
// 			params.PreferredDate = utils.ToNullTime(preferredDate)
// 		}
// 	}

// 	serviceRequest, err := src.db.CreateServiceRequest(c.Request.Context(), params)
// 	if err != nil {
// 		utils.ErrorResponse(c, 500, "Failed to create service request")
// 		return
// 	}

// 	utils.SuccessResponse(c, 201, "Service request created successfully", serviceRequest)
// }

// // GetServiceRequests searches for service requests with filters
// func (src *ServiceRequestController) GetServiceRequests(c *gin.Context) {
// 	var params models.SearchRequestsParams
// 	if err := c.ShouldBindQuery(&params); err != nil {
// 		utils.ErrorResponse(c, 400, "Invalid query parameters")
// 		return
// 	}

// 	searchParams := db.SearchServiceRequestsParams{
// 		Latitude:   params.Latitude,
// 		Longitude:  params.Longitude,
// 		CategoryID: utils.ToNullUUID(params.CategoryID),
// 		Radius:     utils.ToNullFloat64(params.Radius),
// 		Search:     utils.ToNullString(params.Search),
// 		SortBy:     utils.ToNullString(params.SortBy),
// 		Limit:      int32(params.Limit),
// 		Offset:     int32((params.Page - 1) * params.Limit),
// 	}

// 	requests, err := src.db.SearchServiceRequests(c.Request.Context(), searchParams)
// 	if err != nil {
// 		utils.ErrorResponse(c, 500, "Failed to fetch service requests")
// 		return
// 	}

// 	utils.SuccessResponse(c, 200, "Service requests retrieved", requests)
// }

// // GetServiceRequest gets a single service request by ID
// func (src *ServiceRequestController) GetServiceRequest(c *gin.Context) {
// 	requestID := c.Param("id")

// 	request, err := src.db.GetServiceRequest(c.Request.Context(), requestID)
// 	if err != nil {
// 		utils.ErrorResponse(c, 404, "Service request not found")
// 		return
// 	}

// 	utils.SuccessResponse(c, 200, "Service request retrieved", request)
// }

// // GetMyServiceRequests gets service requests for the current client
// func (src *ServiceRequestController) GetMyServiceRequests(c *gin.Context) {
// 	userID := c.MustGet("user_id").(string)

// 	client, err := src.db.GetClientWithUser(c.Request.Context(), userID)
// 	if err != nil {
// 		utils.ErrorResponse(c, 403, "User is not a client")
// 		return
// 	}

// 	page := 1
// 	limit := 20
// 	if p, err := strconv.Atoi(c.Query("page")); err == nil && p > 0 {
// 		page = p
// 	}
// 	if l, err := strconv.Atoi(c.Query("limit")); err == nil && l > 0 && l <= 100 {
// 		limit = l
// 	}

// 	requests, err := src.db.GetRequestsByClient(c.Request.Context(), db.GetRequestsByClientParams{
// 		ClientID: client.ClientID,
// 		Limit:    int32(limit),
// 		Offset:   int32((page - 1) * limit),
// 	})

// 	if err != nil {
// 		utils.ErrorResponse(c, 500, "Failed to fetch service requests")
// 		return
// 	}

// 	utils.SuccessResponse(c, 200, "Service requests retrieved", requests)
// }
