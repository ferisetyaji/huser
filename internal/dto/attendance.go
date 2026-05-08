package dto

import (
	"time"

	"github.com/equal/huser/internal/db"
	"github.com/google/uuid"
)

type CreateAttendanceRequest struct {
	EmployeeID uuid.UUID  `json:"employee_id"`
	Date       string     `json:"date"      vd:"len($) == 10"`
	CheckIn    *time.Time `json:"check_in,omitempty"`
	CheckOut   *time.Time `json:"check_out,omitempty"`
	Status     string     `json:"status"`
	Notes      string     `json:"notes"`
}

type UpdateAttendanceRequest struct {
	CheckIn  *time.Time `json:"check_in,omitempty"`
	CheckOut *time.Time `json:"check_out,omitempty"`
	Status   *string    `json:"status,omitempty"`
	Notes    *string    `json:"notes,omitempty"`
}

type ListAttendancesQuery struct {
	Page  int32 `query:"page"`
	Limit int32 `query:"limit"`
}

type AttendanceResponse struct {
	ID         uuid.UUID  `json:"id"`
	EmployeeID uuid.UUID  `json:"employee_id"`
	Date       string     `json:"date"`
	CheckIn    *time.Time `json:"check_in"`
	CheckOut   *time.Time `json:"check_out"`
	Status     string     `json:"status"`
	Notes      string     `json:"notes"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type ListAttendancesResponse struct {
	Items []AttendanceResponse `json:"items"`
	Total int64                `json:"total"`
	Page  int32                `json:"page"`
	Limit int32                `json:"limit"`
}

func ToAttendanceResponse(a db.Attendance) AttendanceResponse {
	date := ""
	if a.Date.Valid {
		date = a.Date.Time.Format("2006-01-02")
	}
	var checkIn, checkOut *time.Time
	if a.CheckIn.Valid {
		t := a.CheckIn.Time
		checkIn = &t
	}
	if a.CheckOut.Valid {
		t := a.CheckOut.Time
		checkOut = &t
	}
	return AttendanceResponse{
		ID:         a.ID,
		EmployeeID: a.EmployeeID,
		Date:       date,
		CheckIn:    checkIn,
		CheckOut:   checkOut,
		Status:     a.Status,
		Notes:      a.Notes,
		CreatedAt:  a.CreatedAt.Time,
		UpdatedAt:  a.UpdatedAt.Time,
	}
}

func ToAttendanceResponses(items []db.Attendance) []AttendanceResponse {
	out := make([]AttendanceResponse, 0, len(items))
	for _, a := range items {
		out = append(out, ToAttendanceResponse(a))
	}
	return out
}
