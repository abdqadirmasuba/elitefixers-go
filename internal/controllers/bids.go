package controllers

import (
	"github.com/abdqadirmasuba/elitefixers-go/pkg/database"
	"github.com/gin-gonic/gin"
)

type BidController struct {
	db *database.Database
}

func NewBidController(db *database.Database) *BidController {
	return &BidController{db: db}
}

func (bc *BidController) CreateBid(c *gin.Context) {
	userId := c.GetFloat32("user_id")
	c.JSON(200, gin.H{
		"message": "CreateBid endpoint hit",
		"user_id": userId,
	})

}

// // CreateBid creates a new bid on a service request
// func (bc *BidController) CreateBid(c *gin.Context) {
// 	userID := c.MustGet("user_id").(pgtype.UUID)

// 	var req models.CreateBidRequest
// 	if err := c.ShouldBindJSON(&req); err != nil {
// 		utils.ErrorResponse(c, 400, "Invalid request payload")
// 		return
// 	}

// 	// Get provider ID from user ID
// 	provider, err := bc.db.GetProviderWithUser(c.Request.Context(), userID)
// 	if err != nil {
// 		utils.ErrorResponse(c, 403, "User is not a provider")
// 		return
// 	}
// 	// parse request ID string into uuid and convert to pgtype.UUID
// 	uid, err := uuid.Parse(req.RequestID)
// 	if err != nil {
// 		utils.ErrorResponse(c, 400, "Invalid request_id")
// 		return
// 	}
// 	var pgReqID pgtype.UUID
// 	if err := pgReqID.Set(uid); err != nil {
// 		utils.ErrorResponse(c, 400, "Invalid request_id")
// 		return
// 	}

// 	params := sqlc.CreateBidParams{
// 		RequestID:               pgReqID,
// 		ProviderID:              provider.ProviderID,
// 		Amount:                  req.Amount,
// 		ProposalText:            req.ProposalText,
// 		EstimatedHours:          utils.ToNullInt32(int32(req.EstimatedHours)),
// 		EstimatedCompletionDays: utils.ToNullInt32(int32(req.EstimatedCompletionDays)),
// 	}

// 	bid, err := bc.db.CreateBid(c.Request.Context(), params)
// 	if err != nil {
// 		utils.ErrorResponse(c, 500, "Failed to create bid")
// 		return
// 	}

// 	utils.SuccessResponse(c, 201, "Bid created successfully", bid)
// }

// // GetBidsForRequest gets all bids for a service request
// func (bc *BidController) GetBidsForRequest(c *gin.Context) {
// 	requestID := c.Param("request_id")

// 	bids, err := bc.db.GetBidsForRequest(c.Request.Context(), requestID)
// 	if err != nil {
// 		utils.ErrorResponse(c, 500, "Failed to fetch bids")
// 		return
// 	}

// 	utils.SuccessResponse(c, 200, "Bids retrieved", bids)
// }

// // AcceptBid accepts a bid and creates a service assignment
// func (bc *BidController) AcceptBid(c *gin.Context) {
// 	userID := c.MustGet("user_id").(string)
// 	bidID := c.Param("bid_id")

// 	// Verify the user owns the request
// 	client, err := bc.db.GetClientWithUser(c.Request.Context(), userID)
// 	if err != nil {
// 		utils.ErrorResponse(c, 403, "User is not a client")
// 		return
// 	}

// 	// Get bid details
// 	bid, err := bc.db.GetBidWithDetails(c.Request.Context(), pgtype.UUID)
// 	if err != nil {
// 		utils.ErrorResponse(c, 404, "Bid not found")
// 		return
// 	}

// 	// Verify client owns the request
// 	request, err := bc.db.GetServiceRequest(c.Request.Context(), bid.RequestID)
// 	if err != nil || request.ClientID != client.ClientID {
// 		utils.ErrorResponse(c, 403, "Not authorized to accept this bid")
// 		return
// 	}

// 	// Accept bid and create assignment in transaction
// 	acceptedBid, err := bc.db.AcceptBid(c.Request.Context(), pgtype.UUID(bidID))
// 	if err != nil {
// 		utils.ErrorResponse(c, 500, "Failed to accept bid")
// 		return
// 	}

// 	// Reject other bids
// 	err = bc.db.RejectOtherBids(c.Request.Context(), db.RejectOtherBidsParams{
// 		RequestID: bid.RequestID,
// 		BidID:     bidID,
// 	})
// 	if err != nil {
// 		utils.ErrorResponse(c, 500, "Failed to update other bids")
// 		return
// 	}

// 	// Create service assignment
// 	assignment, err := bc.db.CreateAssignment(c.Request.Context(), db.CreateAssignmentParams{
// 		RequestID:    bid.RequestID,
// 		BidID:        bidID,
// 		AgreedAmount: bid.Amount,
// 		AgreedTerms:  bid.ProposalText,
// 	})
// 	if err != nil {
// 		utils.ErrorResponse(c, 500, "Failed to create assignment")
// 		return
// 	}

// 	// Update request status
// 	_, err = bc.db.UpdateRequestStatus(c.Request.Context(), db.UpdateRequestStatusParams{
// 		RequestID: bid.RequestID,
// 		Status:    db.RequestStatusEnumAssigned,
// 	})
// 	if err != nil {
// 		utils.ErrorResponse(c, 500, "Failed to update request status")
// 		return
// 	}

// 	response := map[string]interface{}{
// 		"bid":        acceptedBid,
// 		"assignment": assignment,
// 	}

// 	utils.SuccessResponse(c, 200, "Bid accepted successfully", response)
// }
