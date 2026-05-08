-- name: CreateAttendance :one
INSERT INTO attendances (
    employee_id, date, check_in, check_out, status, notes
) VALUES (
    $1, $2, $3, $4, $5, $6
)
RETURNING *;

-- name: GetAttendanceByID :one
SELECT * FROM attendances WHERE id = $1 LIMIT 1;

-- name: GetAttendanceByEmployeeAndDate :one
SELECT * FROM attendances
WHERE employee_id = $1 AND date = $2
LIMIT 1;

-- name: ListAttendances :many
SELECT * FROM attendances
ORDER BY date DESC, created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountAttendances :one
SELECT COUNT(*) FROM attendances;

-- name: ListAttendancesByEmployee :many
SELECT * FROM attendances
WHERE employee_id = $1
ORDER BY date DESC
LIMIT $2 OFFSET $3;

-- name: CountAttendancesByEmployee :one
SELECT COUNT(*) FROM attendances WHERE employee_id = $1;

-- name: UpdateAttendance :one
UPDATE attendances
SET
    check_in   = COALESCE(sqlc.narg('check_in'), check_in),
    check_out  = COALESCE(sqlc.narg('check_out'), check_out),
    status     = COALESCE(sqlc.narg('status'), status),
    notes      = COALESCE(sqlc.narg('notes'), notes),
    updated_at = NOW()
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: DeleteAttendance :exec
DELETE FROM attendances WHERE id = $1;
