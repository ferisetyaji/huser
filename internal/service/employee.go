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
	ErrEmployeeNotFound       = errors.New("employee not found")
	ErrEmployeeCodeTaken      = errors.New("employee code already taken")
	ErrEmployeeUserTaken      = errors.New("user already has an employee profile")
	ErrEmployeeUserNotFound   = errors.New("user for this employee does not exist")
	ErrEmployeeInvalidHireDate = errors.New("hire_date must be in YYYY-MM-DD format")
)

type EmployeeService struct {
	q db.Querier
}

func NewEmployeeService(q db.Querier) *EmployeeService {
	return &EmployeeService{q: q}
}

type CreateEmployeeInput struct {
	UserID       uuid.UUID
	EmployeeCode string
	Department   string
	Position     string
	Phone        string
	Address      string
	HireDate     string
	Salary       int64
}

func (s *EmployeeService) Create(ctx context.Context, in CreateEmployeeInput) (db.Employee, error) {
	if _, err := s.q.GetUserByID(ctx, in.UserID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.Employee{}, ErrEmployeeUserNotFound
		}
		return db.Employee{}, err
	}

	hireDate, err := parseDate(in.HireDate)
	if err != nil {
		return db.Employee{}, err
	}

	e, err := s.q.CreateEmployee(ctx, db.CreateEmployeeParams{
		UserID:       in.UserID,
		EmployeeCode: strings.TrimSpace(in.EmployeeCode),
		Department:   strings.TrimSpace(in.Department),
		Position:     strings.TrimSpace(in.Position),
		Phone:        strings.TrimSpace(in.Phone),
		Address:      strings.TrimSpace(in.Address),
		HireDate:     hireDate,
		Salary:       in.Salary,
	})
	if err != nil {
		return db.Employee{}, mapEmployeeViolation(err)
	}
	return e, nil
}

func (s *EmployeeService) GetByID(ctx context.Context, id uuid.UUID) (db.Employee, error) {
	e, err := s.q.GetEmployeeByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return db.Employee{}, ErrEmployeeNotFound
	}
	return e, err
}

func (s *EmployeeService) GetByUserID(ctx context.Context, userID uuid.UUID) (db.Employee, error) {
	e, err := s.q.GetEmployeeByUserID(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return db.Employee{}, ErrEmployeeNotFound
	}
	return e, err
}

func (s *EmployeeService) List(ctx context.Context, page, limit int32) ([]db.Employee, int64, error) {
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * limit
	items, err := s.q.ListEmployees(ctx, db.ListEmployeesParams{Limit: limit, Offset: offset})
	if err != nil {
		return nil, 0, err
	}
	total, err := s.q.CountEmployees(ctx)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

type UpdateEmployeeInput struct {
	EmployeeCode *string
	Department   *string
	Position     *string
	Phone        *string
	Address      *string
	HireDate     *string
	Salary       *int64
	IsActive     *bool
}

func (s *EmployeeService) Update(ctx context.Context, id uuid.UUID, in UpdateEmployeeInput) (db.Employee, error) {
	params := db.UpdateEmployeeParams{
		ID:           id,
		EmployeeCode: trimPtr(in.EmployeeCode),
		Department:   trimPtr(in.Department),
		Position:     trimPtr(in.Position),
		Phone:        trimPtr(in.Phone),
		Address:      in.Address,
		Salary:       in.Salary,
		IsActive:     in.IsActive,
	}

	if in.HireDate != nil {
		hd, err := parseDate(*in.HireDate)
		if err != nil {
			return db.Employee{}, err
		}
		params.HireDate = &hd
	}

	e, err := s.q.UpdateEmployee(ctx, params)
	if errors.Is(err, pgx.ErrNoRows) {
		return db.Employee{}, ErrEmployeeNotFound
	}
	if err != nil {
		return db.Employee{}, mapEmployeeViolation(err)
	}
	return e, nil
}

func (s *EmployeeService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.q.DeleteEmployee(ctx, id)
}

func parseDate(s string) (pgtype.Date, error) {
	t, err := time.Parse("2006-01-02", strings.TrimSpace(s))
	if err != nil {
		return pgtype.Date{}, ErrEmployeeInvalidHireDate
	}
	return pgtype.Date{Time: t, Valid: true}, nil
}

func trimPtr(p *string) *string {
	if p == nil {
		return nil
	}
	v := strings.TrimSpace(*p)
	return &v
}

func mapEmployeeViolation(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			switch pgErr.ConstraintName {
			case "employees_employee_code_key":
				return ErrEmployeeCodeTaken
			case "employees_user_id_key":
				return ErrEmployeeUserTaken
			}
		case "23503":
			return ErrEmployeeUserNotFound
		}
	}
	return err
}
