-- name: CreateAssignment :one
INSERT INTO service_assignments (
    request_id, bid_id, agreed_amount, agreed_terms
) VALUES ($1, $2, $3, $4) 
RETURNING *;

-- name: GetAssignment :one
SELECT 
    sa.*,
    sr.title,
    sr.description,
    b.proposal_text,
    u1.first_name as client_first_name,
    u1.last_name as client_last_name,
    u2.first_name as provider_first_name,
    u2.last_name as provider_last_name,
    p.business_name
FROM service_assignments sa
JOIN service_requests sr ON sa.request_id = sr.request_id
JOIN bids b ON sa.bid_id = b.bid_id
JOIN clients c ON sr.client_id = c.client_id
JOIN users u1 ON c.client_id = u1.user_id
JOIN providers p ON b.provider_id = p.provider_id
JOIN users u2 ON p.provider_id = u2.user_id
WHERE sa.assignment_id = $1;

-- name: UpdateAssignmentStatus :one
UPDATE service_assignments 
SET assignment_status = $2 
WHERE assignment_id = $1 
RETURNING *;

-- name: GetActiveAssignments :many
SELECT 
    sa.*,
    sr.title,
    c.category_name,
    u1.first_name as client_first_name,
    u2.first_name as provider_first_name
FROM service_assignments sa
JOIN service_requests sr ON sa.request_id = sr.request_id
JOIN categories c ON sr.category_id = c.category_id
JOIN clients cl ON sr.client_id = cl.client_id
JOIN users u1 ON cl.client_id = u1.user_id
JOIN providers p ON sa.bid_id = p.provider_id
JOIN users u2 ON p.provider_id = u2.user_id
WHERE sa.assignment_status IN ('scheduled', 'in_progress')
ORDER BY sa.assigned_at DESC;