-- name: CreateEmployee :one
INSERT INTO employees (
    user_id, employee_code, department, position, phone, address, hire_date, salary
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
)
RETURNING *;

-- name: GetEmployeeByID :one
SELECT * FROM employees WHERE id = $1 LIMIT 1;

-- name: GetEmployeeByUserID :one
SELECT * FROM employees WHERE user_id = $1 LIMIT 1;

-- name: GetEmployeeByCode :one
SELECT * FROM employees WHERE employee_code = $1 LIMIT 1;

-- name: ListEmployees :many
SELECT * FROM employees
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountEmployees :one
SELECT COUNT(*) FROM employees;

-- name: UpdateEmployee :one
UPDATE employees
SET
    employee_code = COALESCE(sqlc.narg('employee_code'), employee_code),
    department    = COALESCE(sqlc.narg('department'), department),
    position      = COALESCE(sqlc.narg('position'), position),
    phone         = COALESCE(sqlc.narg('phone'), phone),
    address       = COALESCE(sqlc.narg('address'), address),
    hire_date     = COALESCE(sqlc.narg('hire_date'), hire_date),
    salary        = COALESCE(sqlc.narg('salary'), salary),
    is_active     = COALESCE(sqlc.narg('is_active'), is_active),
    updated_at    = NOW()
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: DeleteEmployee :exec
DELETE FROM employees WHERE id = $1;
