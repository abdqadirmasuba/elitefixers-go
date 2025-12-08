-- name: CreateBid :one
INSERT INTO bids (
    request_id, provider_id, amount, proposal_text,
    estimated_hours, estimated_completion_days
) VALUES ($1, $2, $3, $4, $5, $6) 
RETURNING *;

-- name: UpdateBid :one
UPDATE bids 
SET 
    amount = $2,
    proposal_text = $3,
    estimated_hours = $4,
    estimated_completion_days = $5,
    updated_at = now()
WHERE bid_id = $1 
RETURNING *;

-- name: CreateBidRevision :one
INSERT INTO bid_revisions (
    bid_id, amount, proposal_text, revision_number
) VALUES ($1, $2, $3, $4) 
RETURNING *;

-- name: GetBidWithDetails :one
SELECT 
    b.*,
    u.first_name as provider_first_name,
    u.last_name as provider_last_name,
    p.business_name,
    p.average_rating,
    p.total_reviews
FROM bids b
JOIN providers p ON b.provider_id = p.provider_id
JOIN users u ON p.provider_id = u.user_id
WHERE b.bid_id = $1;

-- name: GetBidsForRequest :many
SELECT 
    b.*,
    u.first_name as provider_first_name,
    u.last_name as provider_last_name,
    p.business_name,
    p.average_rating,
    p.total_reviews
FROM bids b
JOIN providers p ON b.provider_id = p.provider_id
JOIN users u ON p.provider_id = u.user_id
WHERE b.request_id = $1 
ORDER BY b.amount ASC;

-- name: GetProviderBids :many
SELECT 
    b.*,
    sr.title as request_title,
    sr.status as request_status,
    c.category_name
FROM bids b
JOIN service_requests sr ON b.request_id = sr.request_id
JOIN categories c ON sr.category_id = c.category_id
WHERE b.provider_id = $1
ORDER BY b.created_at DESC
LIMIT $2 OFFSET $3;

-- name: AcceptBid :one
UPDATE bids 
SET bid_status = 'accepted', updated_at = now() 
WHERE bid_id = $1 
RETURNING *;

-- name: RejectOtherBids :exec
UPDATE bids 
SET bid_status = 'rejected', updated_at = now() 
WHERE request_id = $1 AND bid_id != $2;