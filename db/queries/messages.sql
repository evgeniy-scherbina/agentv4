-- name: CreateMessage :one
INSERT INTO messages (conv_id, text)
VALUES (?, ?)
RETURNING *;

-- name: GetMessagesByConversation :many
SELECT * FROM messages
WHERE conv_id = ?
ORDER BY id;

-- name: DeleteMessage :exec
DELETE FROM messages
WHERE id = ?;

-- name: DeleteMessagesByConversation :exec
DELETE FROM messages
WHERE conv_id = ?;

