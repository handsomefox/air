-- name: GetDevices :many
SELECT * FROM devices;

-- name: GetDevice :one
SELECT * FROM devices
WHERE id = ? LIMIT 1;
