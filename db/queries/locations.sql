-- name: CreateLocation :one
INSERT INTO locations (
    user_id, address, city, state, country, postal_code,
    coordinates, is_primary, location_type
) VALUES (
    $1, $2, $3, $4, $5, $6,
    ST_SetSRID(ST_MakePoint($7, $8), 4326), $9, $10
) RETURNING *;

-- name: GetUserLocations :many
SELECT * FROM locations 
WHERE user_id = $1 
ORDER BY is_primary DESC, created_at DESC;

-- name: SetPrimaryLocation :exec
UPDATE locations 
SET is_primary = false 
WHERE user_id = $1;

-- name: CreateServiceArea :one
INSERT INTO provider_service_areas (
    provider_id, location_id, coverage_radius_km, area_name
) VALUES ($1, $2, $3, $4) RETURNING *;

-- name: GetProviderServiceAreas :many
SELECT psa.*, l.address, l.city, l.state, l.country
FROM provider_service_areas psa
JOIN locations l ON psa.location_id = l.location_id
WHERE psa.provider_id = $1;

-- name: FindProvidersInRadius :many
SELECT 
    p.provider_id,
    u.first_name,
    u.last_name,
    p.business_name,
    ST_Distance(l.coordinates, ST_SetSRID(ST_MakePoint($1, $2), 4326)) as distance_meters
FROM providers p
JOIN users u ON p.provider_id = u.user_id
JOIN locations l ON p.provider_id = l.user_id
WHERE l.location_type = 'business'
    AND ST_DWithin(l.coordinates, ST_SetSRID(ST_MakePoint($1, $2), 4326), $3)
    AND p.verification_status = 'verified'
ORDER BY distance_meters ASC;