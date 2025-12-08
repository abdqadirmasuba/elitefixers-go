-- name: CreateUserDocument :one
INSERT INTO user_documents (
    user_id, document_type_id, document_url, expires_at
) VALUES ($1, $2, $3, $4) 
RETURNING *;

-- name: GetUserDocuments :many
SELECT 
    ud.*,
    dt.type_name,
    dt.description
FROM user_documents ud
JOIN document_types dt ON ud.document_type_id = dt.type_id
WHERE ud.user_id = $1
ORDER BY ud.uploaded_at DESC;

-- name: UpdateDocumentVerification :one
UPDATE user_documents 
SET 
    verification_status = $2,
    verified_by = $3,
    verified_at = now(),
    rejection_reason = $4
WHERE document_id = $1 
RETURNING *;