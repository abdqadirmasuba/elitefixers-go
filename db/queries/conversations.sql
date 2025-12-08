-- name: CreateConversation :one
INSERT INTO conversations (request_id) 
VALUES ($1) 
RETURNING *;

-- name: AddConversationParticipant :exec
INSERT INTO conversation_participants (conversation_id, user_id) 
VALUES ($1, $2);

-- name: CreateMessage :one
INSERT INTO messages (
    conversation_id, sender_id, message_text, message_type, media_url
) VALUES ($1, $2, $3, $4, $5) 
RETURNING *;

-- name: GetConversationMessages :many
SELECT 
    m.*,
    u.first_name,
    u.last_name,
    u.avatar_url
FROM messages m
JOIN users u ON m.sender_id = u.user_id
WHERE m.conversation_id = $1
ORDER BY m.sent_at ASC
LIMIT $2 OFFSET $3;

-- name: GetUserConversations :many
SELECT 
    c.*,
    sr.title as request_title,
    sr.request_id,
    COUNT(m.message_id) as message_count,
    MAX(m.sent_at) as last_message_time
FROM conversations c
JOIN conversation_participants cp ON c.conversation_id = cp.conversation_id
JOIN service_requests sr ON c.request_id = sr.request_id
LEFT JOIN messages m ON c.conversation_id = m.conversation_id
WHERE cp.user_id = $1
GROUP BY c.conversation_id, sr.title, sr.request_id
ORDER BY last_message_time DESC NULLS LAST;