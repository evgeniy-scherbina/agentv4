-- name: CreateConversation :one
INSERT INTO conversations (id)
VALUES (?)
RETURNING *;

-- name: GetConversation :one
SELECT * FROM conversations
WHERE id = ? LIMIT 1;

-- name: ListConversations :many
SELECT * FROM conversations
ORDER BY id;

-- name: DeleteConversation :exec
DELETE FROM conversations
WHERE id = ?;

