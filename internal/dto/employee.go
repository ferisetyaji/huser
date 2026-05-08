package dto

import (
	"time"

	"github.com/equal/huser/internal/db"
	"github.com/google/uuid"
)

type CreateEmployeeRequest struct {
	UserID       uuid.UUID `json:"user_id"`
	EmployeeCode string    `json:"employee_code" vd:"len($) >= 1 && len($) <= 50"`
	Department   string    `json:"department"    vd:"len($) >= 1 && len($) <= 100"`
	Position     string    `json:"position"      vd:"len($) >= 1 && len($) <= 100"`
	Phone        string    `json:"phone"         vd:"len($) <= 50"`
	Address      string    `json:"address"`
	HireDate     string    `json:"hire_date"     vd:"len($) == 10"`
	Salary       int64     `json:"salary"        vd:"$ >= 0"`
}

type UpdateEmployeeRequest struct {
	EmployeeCode *string `json:"employee_code,omitempty"`
	Department   *string `json:"department,omitempty"`
	Position     *string `json:"position,omitempty"`
	Phone        *string `json:"phone,omitempty"`
	Address      *string `json:"address,omitempty"`
	HireDate     *string `json:"hire_date,omitempty"`
	Salary       *int64  `json:"salary,omitempty"`
	IsActive     *bool   `json:"is_active,omitempty"`
}

type ListEmployeesQuery struct {
	Page  int32 `query:"page"`
	Limit int32 `query:"limit"`
}

type EmployeeResponse struct {
	ID           uuid.UUID `json:"id"`
	UserID       uuid.UUID `json:"user_id"`
	EmployeeCode string    `json:"employee_code"`
	Department   string    `json:"department"`
	Position     string    `json:"position"`
	Phone        string    `json:"phone"`
	Address      string    `json:"address"`
	HireDate     string    `json:"hire_date"`
	Salary       int64     `json:"salary"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type ListEmployeesResponse struct {
	Items []EmployeeResponse `json:"items"`
	Total int64              `json:"total"`
	Page  int32              `json:"page"`
	Limit int32              `json:"limit"`
}

func ToEmployeeResponse(e db.Employee) EmployeeResponse {
	hireDate := ""
	if e.HireDate.Valid {
		hireDate = e.HireDate.Time.Format("2006-01-02")
	}
	return EmployeeResponse{
		ID:           e.ID,
		UserID:       e.UserID,
		EmployeeCode: e.EmployeeCode,
		Department:   e.Department,
		Position:     e.Position,
		Phone:        e.Phone,
		Address:      e.Address,
		HireDate:     hireDate,
		Salary:       e.Salary,
		IsActive:     e.IsActive,
		CreatedAt:    e.CreatedAt.Time,
		UpdatedAt:    e.UpdatedAt.Time,
	}
}

func ToEmployeeResponses(items []db.Employee) []EmployeeResponse {
	out := make([]EmployeeResponse, 0, len(items))
	for _, e := range items {
		out = append(out, ToEmployeeResponse(e))
	}
	return out
}
