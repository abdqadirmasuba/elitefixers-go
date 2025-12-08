-- name: CreateNotification :one
INSERT INTO notifications (
    user_id, title, message, notification_type,
    related_entity_type, related_entity_id
) VALUES ($1, $2, $3, $4, $5, $6) 
RETURNING *;

-- name: GetUserNotifications :many
SELECT * FROM notifications 
WHERE user_id = $1 
ORDER BY created_at DESC 
LIMIT $2 OFFSET $3;

-- name: MarkNotificationAsRead :exec
UPDATE notifications 
SET is_read = true 
WHERE notification_id = $1;

-- name: GetUnreadNotificationCount :one
SELECT COUNT(*) FROM notifications 
WHERE user_id = $1 AND is_read = false;