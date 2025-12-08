-- name: CreateClient :one
INSERT INTO clients (client_id, preferred_contact_method)
VALUES ($1, $2) RETURNING *;

-- name: CreateProvider :one
INSERT INTO providers (
    provider_id, business_name, business_description, 
    years_of_experience, is_individual, team_size
) VALUES (
    $1, $2, $3, $4, $5, $6
) RETURNING *;

-- name: GetClientWithUser :one
SELECT 
    c.*,
    u.email, u.phone, u.first_name, u.last_name, u.avatar_url,
    u.is_verified, u.created_at as user_created_at
FROM clients c
JOIN users u ON c.client_id = u.user_id
WHERE c.client_id = $1;

-- name: GetProviderWithUser :one
SELECT 
    p.*,
    u.email, u.phone, u.first_name, u.last_name, u.avatar_url,
    u.is_verified, u.created_at as user_created_at
FROM providers p
JOIN users u ON p.provider_id = u.user_id
WHERE p.provider_id = $1;

-- name: UpdateProviderVerification :one
UPDATE providers 
SET 
    verification_status = $2,
    is_verified = $3,
    updated_at = now()
WHERE provider_id = $1 
RETURNING *;

-- name: UpdateProviderRating :one
UPDATE providers 
SET 
    average_rating = $2,
    total_reviews = $3
WHERE provider_id = $1 
RETURNING *;