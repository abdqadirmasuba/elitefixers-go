-- name: CreateServiceRequest :one
INSERT INTO service_requests (
    client_id, category_id, title, description, location_id,
    urgency, preferred_date, preferred_time, budget_min, budget_max,
    bidding_end_time
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
) RETURNING *;

-- name: GetServiceRequest :one
SELECT 
    sr.*,
    c.category_name,
    l.address, l.city, l.state, l.country,
    u.first_name as client_first_name,
    u.last_name as client_last_name
FROM service_requests sr
JOIN categories c ON sr.category_id = c.category_id
JOIN locations l ON sr.location_id = l.location_id
JOIN clients cl ON sr.client_id = cl.client_id
JOIN users u ON cl.client_id = u.user_id
WHERE sr.request_id = $1;

-- name: GetRequestsByClient :many
SELECT 
    sr.*,
    c.category_name,
    COUNT(b.bid_id) as bid_count
FROM service_requests sr
JOIN categories c ON sr.category_id = c.category_id
LEFT JOIN bids b ON sr.request_id = b.request_id
WHERE sr.client_id = $1
GROUP BY sr.request_id, c.category_name
ORDER BY sr.created_at DESC
LIMIT $2 OFFSET $3;

-- name: SearchServiceRequests :many
SELECT 
    sr.*,
    c.category_name,
    l.city,
    l.state,
    ST_Distance(l.coordinates, ST_SetSRID(ST_MakePoint($1, $2), 4326)) as distance_meters,
    COUNT(b.bid_id) as bid_count
FROM service_requests sr
JOIN categories c ON sr.category_id = c.category_id
JOIN locations l ON sr.location_id = l.location_id
LEFT JOIN bids b ON sr.request_id = b.request_id
WHERE sr.status = 'open'
    AND ($3::uuid IS NULL OR sr.category_id = $3)
    AND ($4::numeric IS NULL OR ST_DWithin(l.coordinates, ST_SetSRID(ST_MakePoint($1, $2), 4326), $4))
    AND ($5::text IS NULL OR sr.title ILIKE '%' || $5 || '%')
GROUP BY sr.request_id, c.category_name, l.location_id
ORDER BY 
    CASE WHEN $6 = 'distance' THEN distance_meters END ASC,
    CASE WHEN $6 = 'urgent' THEN 
        CASE sr.urgency 
            WHEN 'emergency' THEN 1 
            WHEN 'high' THEN 2 
            WHEN 'medium' THEN 3 
            ELSE 4 
        END 
    END ASC,
    sr.created_at DESC
LIMIT $7 OFFSET $8;

-- name: UpdateRequestStatus :one
UPDATE service_requests 
SET status = $2, updated_at = now() 
WHERE request_id = $1 
RETURNING *;