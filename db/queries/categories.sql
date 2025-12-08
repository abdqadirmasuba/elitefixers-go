-- name: CreateCategory :one
INSERT INTO categories (
    category_name, category_description, icon_url, created_by
) VALUES ($1, $2, $3, $4) RETURNING *;

-- name: GetCategories :many
SELECT * FROM categories 
WHERE is_active = true 
ORDER BY category_name;

-- name: GetCategoriesByGroup :many
SELECT c.* 
FROM categories c
JOIN category_groups cg ON c.category_id = cg.category_id
WHERE cg.group_id = $1 AND c.is_active = true
ORDER BY c.category_name;

-- name: CreateProviderService :one
INSERT INTO provider_services (
    provider_id, category_id, description, base_price,
    price_type, min_price, max_price
) VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetProviderServices :many
SELECT ps.*, c.category_name, c.icon_url
FROM provider_services ps
JOIN categories c ON ps.category_id = c.category_id
WHERE ps.provider_id = $1 AND ps.is_active = true;