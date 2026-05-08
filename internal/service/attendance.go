package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/equal/huser/internal/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	ErrAttendanceNotFound        = errors.New("attendance not found")
	ErrAttendanceAlreadyExists   = errors.New("attendance already recorded for this date")
	ErrAttendanceAlreadyCheckedIn  = errors.New("already checked in today")
	ErrAttendanceAlreadyCheckedOut = errors.New("already checked out today")
	ErrAttendanceNotCheckedIn      = errors.New("no check-in record for today")
	ErrAttendanceInvalidDate       = errors.New("date must be in YYYY-MM-DD format")
	ErrAttendanceInvalidStatus     = errors.New("invalid attendance status")
)

var allowedAttendanceStatuses = map[string]struct{}{
	"present": {},
	"absent":  {},
	"late":    {},
	"leave":   {},
	"sick":    {},
}

type AttendanceService struct {
	q db.Querier
}

func NewAttendanceService(q db.Querier) *AttendanceService {
	return &AttendanceService{q: q}
}

type CreateAttendanceInput struct {
	EmployeeID uuid.UUID
	Date       string
	CheckIn    *time.Time
	CheckOut   *time.Time
	Status     string
	Notes      string
}

func (s *AttendanceService) Create(ctx context.Context, in CreateAttendanceInput) (db.Attendance, error) {
	if _, err := s.q.GetEmployeeByID(ctx, in.EmployeeID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.Attendance{}, ErrEmployeeNotFound
		}
		return db.Attendance{}, err
	}

	date, err := parseDate(in.Date)
	if err != nil {
		return db.Attendance{}, ErrAttendanceInvalidDate
	}

	status := strings.TrimSpace(in.Status)
	if status == "" {
		status = "present"
	}
	if _, ok := allowedAttendanceStatuses[status]; !ok {
		return db.Attendance{}, ErrAttendanceInvalidStatus
	}

	a, err := s.q.CreateAttendance(ctx, db.CreateAttendanceParams{
		EmployeeID: in.EmployeeID,
		Date:       date,
		CheckIn:    timePtrToPg(in.CheckIn),
		CheckOut:   timePtrToPg(in.CheckOut),
		Status:     status,
		Notes:      strings.TrimSpace(in.Notes),
	})
	if err != nil {
		return db.Attendance{}, mapAttendanceViolation(err)
	}
	return a, nil
}

func (s *AttendanceService) GetByID(ctx context.Context, id uuid.UUID) (db.Attendance, error) {
	a, err := s.q.GetAttendanceByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return db.Attendance{}, ErrAttendanceNotFound
	}
	return a, err
}

func (s *AttendanceService) List(ctx context.Context, page, limit int32) ([]db.Attendance, int64, error) {
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * limit
	items, err := s.q.ListAttendances(ctx, db.ListAttendancesParams{Limit: limit, Offset: offset})
	if err != nil {
		return nil, 0, err
	}
	total, err := s.q.CountAttendances(ctx)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (s *AttendanceService) ListByEmployee(ctx context.Context, employeeID uuid.UUID, page, limit int32) ([]db.Attendance, int64, error) {
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * limit
	items, err := s.q.ListAttendancesByEmployee(ctx, db.ListAttendancesByEmployeeParams{
		EmployeeID: employeeID,
		Limit:      limit,
		Offset:     offset,
	})
	if err != nil {
		return nil, 0, err
	}
	total, err := s.q.CountAttendancesByEmployee(ctx, employeeID)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (s *AttendanceService) ListByUserID(ctx context.Context, userID uuid.UUID, page, limit int32) ([]db.Attendance, int64, error) {
	emp, err := s.q.GetEmployeeByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, 0, ErrEmployeeNotFound
		}
		return nil, 0, err
	}
	return s.ListByEmployee(ctx, emp.ID, page, limit)
}

type UpdateAttendanceInput struct {
	CheckIn  *time.Time
	CheckOut *time.Time
	Status   *string
	Notes    *string
}

func (s *AttendanceService) Update(ctx context.Context, id uuid.UUID, in UpdateAttendanceInput) (db.Attendance, error) {
	params := db.UpdateAttendanceParams{ID: id, Notes: trimPtr(in.Notes)}

	if in.Status != nil {
		v := strings.TrimSpace(*in.Status)
		if _, ok := allowedAttendanceStatuses[v]; !ok {
			return db.Attendance{}, ErrAttendanceInvalidStatus
		}
		params.Status = &v
	}
	if in.CheckIn != nil {
		ts := pgtype.Timestamptz{Time: *in.CheckIn, Valid: true}
		params.CheckIn = &ts
	}
	if in.CheckOut != nil {
		ts := pgtype.Timestamptz{Time: *in.CheckOut, Valid: true}
		params.CheckOut = &ts
	}

	a, err := s.q.UpdateAttendance(ctx, params)
	if errors.Is(err, pgx.ErrNoRows) {
		return db.Attendance{}, ErrAttendanceNotFound
	}
	return a, err
}

func (s *AttendanceService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.q.DeleteAttendance(ctx, id)
}

func (s *AttendanceService) CheckInForUser(ctx context.Context, userID uuid.UUID) (db.Attendance, error) {
	emp, err := s.q.GetEmployeeByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.Attendance{}, ErrEmployeeNotFound
		}
		return db.Attendance{}, err
	}

	now := time.Now()
	today := pgtype.Date{Time: time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()), Valid: true}

	existing, err := s.q.GetAttendanceByEmployeeAndDate(ctx, db.GetAttendanceByEmployeeAndDateParams{
		EmployeeID: emp.ID,
		Date:       today,
	})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return db.Attendance{}, err
	}
	if err == nil && existing.CheckIn.Valid {
		return db.Attendance{}, ErrAttendanceAlreadyCheckedIn
	}

	if err == nil {
		ts := pgtype.Timestamptz{Time: now, Valid: true}
		updated, uerr := s.q.UpdateAttendance(ctx, db.UpdateAttendanceParams{
			ID:      existing.ID,
			CheckIn: &ts,
		})
		return updated, uerr
	}

	a, cerr := s.q.CreateAttendance(ctx, db.CreateAttendanceParams{
		EmployeeID: emp.ID,
		Date:       today,
		CheckIn:    pgtype.Timestamptz{Time: now, Valid: true},
		Status:     "present",
	})
	if cerr != nil {
		return db.Attendance{}, mapAttendanceViolation(cerr)
	}
	return a, nil
}

func (s *AttendanceService) CheckOutForUser(ctx context.Context, userID uuid.UUID) (db.Attendance, error) {
	emp, err := s.q.GetEmployeeByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.Attendance{}, ErrEmployeeNotFound
		}
		return db.Attendance{}, err
	}

	now := time.Now()
	today := pgtype.Date{Time: time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()), Valid: true}

	existing, err := s.q.GetAttendanceByEmployeeAndDate(ctx, db.GetAttendanceByEmployeeAndDateParams{
		EmployeeID: emp.ID,
		Date:       today,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.Attendance{}, ErrAttendanceNotCheckedIn
		}
		return db.Attendance{}, err
	}
	if !existing.CheckIn.Valid {
		return db.Attendance{}, ErrAttendanceNotCheckedIn
	}
	if existing.CheckOut.Valid {
		return db.Attendance{}, ErrAttendanceAlreadyCheckedOut
	}

	ts := pgtype.Timestamptz{Time: now, Valid: true}
	return s.q.UpdateAttendance(ctx, db.UpdateAttendanceParams{
		ID:       existing.ID,
		CheckOut: &ts,
	})
}

func timePtrToPg(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *t, Valid: true}
}

func mapAttendanceViolation(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return ErrAttendanceAlreadyExists
		case "23503":
			return ErrEmployeeNotFound
		}
	}
	return err
}
