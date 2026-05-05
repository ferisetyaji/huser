package service

import (
	"context"
	"errors"
	"strings"

	"github.com/equal/huser/internal/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrNotFound        = errors.New("user not found")
	ErrEmailTaken      = errors.New("email already taken")
	ErrUsernameTaken   = errors.New("username already taken")
	ErrInvalidPassword = errors.New("invalid password")
)

type UserService struct {
	q          db.Querier
	bcryptCost int
}

func NewUserService(q db.Querier, bcryptCost int) *UserService {
	return &UserService{q: q, bcryptCost: bcryptCost}
}

type CreateUserInput struct {
	Email    string
	Username string
	FullName string
	Password string
	Role     string
}

func (s *UserService) Create(ctx context.Context, in CreateUserInput) (db.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), s.bcryptCost)
	if err != nil {
		return db.User{}, err
	}
	role := in.Role
	if role == "" {
		role = "user"
	}
	u, err := s.q.CreateUser(ctx, db.CreateUserParams{
		Email:        strings.ToLower(strings.TrimSpace(in.Email)),
		Username:     strings.TrimSpace(in.Username),
		FullName:     strings.TrimSpace(in.FullName),
		PasswordHash: string(hash),
		Role:         role,
	})
	if err != nil {
		return db.User{}, mapUniqueViolation(err)
	}
	return u, nil
}

func (s *UserService) GetByID(ctx context.Context, id uuid.UUID) (db.User, error) {
	u, err := s.q.GetUserByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return db.User{}, ErrNotFound
	}
	return u, err
}

func (s *UserService) List(ctx context.Context, page, limit int32) ([]db.User, int64, error) {
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * limit
	users, err := s.q.ListUsers(ctx, db.ListUsersParams{Limit: limit, Offset: offset})
	if err != nil {
		return nil, 0, err
	}
	total, err := s.q.CountUsers(ctx)
	if err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

type UpdateUserInput struct {
	Email    *string
	Username *string
	FullName *string
	Role     *string
	IsActive *bool
}

func (s *UserService) Update(ctx context.Context, id uuid.UUID, in UpdateUserInput) (db.User, error) {
	if in.Email != nil {
		v := strings.ToLower(strings.TrimSpace(*in.Email))
		in.Email = &v
	}
	u, err := s.q.UpdateUser(ctx, db.UpdateUserParams{
		ID:       id,
		Email:    in.Email,
		Username: in.Username,
		FullName: in.FullName,
		Role:     in.Role,
		IsActive: in.IsActive,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return db.User{}, ErrNotFound
	}
	if err != nil {
		return db.User{}, mapUniqueViolation(err)
	}
	return u, nil
}

func (s *UserService) UpdatePassword(ctx context.Context, id uuid.UUID, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), s.bcryptCost)
	if err != nil {
		return err
	}
	return s.q.UpdateUserPassword(ctx, db.UpdateUserPasswordParams{
		ID:           id,
		PasswordHash: string(hash),
	})
}

func (s *UserService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.q.DeleteUser(ctx, id)
}

func mapUniqueViolation(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch pgErr.ConstraintName {
		case "users_email_key":
			return ErrEmailTaken
		case "users_username_key":
			return ErrUsernameTaken
		}
	}
	return err
}
