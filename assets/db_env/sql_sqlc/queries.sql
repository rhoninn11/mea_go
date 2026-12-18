
-- name: TakeTask :one
UPDATE tasks
SET state = 'taken', worker = $1
WHERE id = (
    SELECT id FROM tasks WHERE state = 'none'
    ORDER BY id LIMIT 1
    FOR UPDATE SKIP LOCKED
)
RETURNING *;
 

-- name: SpawnTask :exec
INSERT INTO tasks (name, description) VALUES ($1, $2);

-- name: SetError :exec
UPDATE tasks SET error = $2 WHERE id = $1; 

-- name: ChangeState :exec
UPDATE tasks SET state = $2 WHERE id = $1;