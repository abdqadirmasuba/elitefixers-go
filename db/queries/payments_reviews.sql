-- name: CreatePayment :one
INSERT INTO payments (
    assignment_id, client_id, provider_id, amount, payment_method
) VALUES ($1, $2, $3, $4, $5) 
RETURNING *;

-- name: UpdatePaymentStatus :one
UPDATE payments 
SET payment_status = $2, paid_at = now() 
WHERE payment_id = $1 
RETURNING *;

-- name: CreateReview :one
INSERT INTO reviews (
    assignment_id, client_id, provider_id, rating, review_text
) VALUES ($1, $2, $3, $4, $5) 
RETURNING *;

-- name: GetProviderReviews :many
SELECT 
    r.*,
    u.first_name as client_first_name,
    u.last_name as client_last_name,
    sr.title as service_title
FROM reviews r
JOIN clients c ON r.client_id = c.client_id
JOIN users u ON c.client_id = u.user_id
JOIN service_assignments sa ON r.assignment_id = sa.assignment_id
JOIN service_requests sr ON sa.request_id = sr.request_id
WHERE r.provider_id = $1
ORDER BY r.created_at DESC
LIMIT $2 OFFSET $3;

-- name: CheckReviewEligibility :one
SELECT 
    sa.assignment_id,
    p.payment_status,
    CASE 
        WHEN r.review_id IS NOT NULL THEN true 
        ELSE false 
    END as has_reviewed
FROM service_assignments sa
LEFT JOIN payments p ON sa.assignment_id = p.assignment_id
LEFT JOIN reviews r ON sa.assignment_id = r.assignment_id
WHERE sa.assignment_id = $1 
    AND sa.assignment_status = 'completed'
    AND p.payment_status = 'completed';