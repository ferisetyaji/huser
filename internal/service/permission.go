package service

import (
	"context"
	"errors"
	"strings"

	"github.com/equal/huser/internal/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrPermissionNotFound  = errors.New("permission not found")
	ErrPermissionCodeTaken = errors.New("permission code already taken")
)

type PermissionService struct {
	q db.Querier
}

func NewPermissionService(q db.Querier) *PermissionService {
	return &PermissionService{q: q}
}

type CreatePermissionInput struct {
	Code        string
	Description string
}

func (s *PermissionService) Create(ctx context.Context, in CreatePermissionInput) (db.Permission, error) {
	p, err := s.q.CreatePermission(ctx, db.CreatePermissionParams{
		Code:        strings.TrimSpace(in.Code),
		Description: in.Description,
	})
	if err != nil {
		return db.Permission{}, mapPermissionViolation(err)
	}
	return p, nil
}

func (s *PermissionService) GetByID(ctx context.Context, id uuid.UUID) (db.Permission, error) {
	p, err := s.q.GetPermissionByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return db.Permission{}, ErrPermissionNotFound
	}
	return p, err
}

func (s *PermissionService) GetByCode(ctx context.Context, code string) (db.Permission, error) {
	p, err := s.q.GetPermissionByCode(ctx, strings.TrimSpace(code))
	if errors.Is(err, pgx.ErrNoRows) {
		return db.Permission{}, ErrPermissionNotFound
	}
	return p, err
}

func (s *PermissionService) List(ctx context.Context, page, limit int32) ([]db.Permission, int64, error) {
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * limit
	items, err := s.q.ListPermissions(ctx, db.ListPermissionsParams{Limit: limit, Offset: offset})
	if err != nil {
		return nil, 0, err
	}
	total, err := s.q.CountPermissions(ctx)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

type UpdatePermissionInput struct {
	Code        *string
	Description *string
}

func (s *PermissionService) Update(ctx context.Context, id uuid.UUID, in UpdatePermissionInput) (db.Permission, error) {
	var code *string
	if in.Code != nil {
		v := strings.TrimSpace(*in.Code)
		code = &v
	}
	p, err := s.q.UpdatePermission(ctx, db.UpdatePermissionParams{
		ID:          id,
		Code:        code,
		Description: in.Description,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return db.Permission{}, ErrPermissionNotFound
	}
	if err != nil {
		return db.Permission{}, mapPermissionViolation(err)
	}
	return p, nil
}

func (s *PermissionService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.q.DeletePermission(ctx, id)
}

// --- user_permissions ---

// Grant resolves either an ID or a code to a permission and grants it to user.
// Returns the resolved permission so callers can echo it back.
func (s *PermissionService) Grant(ctx context.Context, userID uuid.UUID, permissionID *uuid.UUID, code *string) (db.Permission, error) {
	perm, err := s.resolvePermission(ctx, permissionID, code)
	if err != nil {
		return db.Permission{}, err
	}

	if err := s.q.GrantPermissionToUser(ctx, db.GrantPermissionToUserParams{
		UserID:       userID,
		PermissionID: perm.ID,
	}); err != nil {
		// FK violations on user_id mean the user is gone.
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return db.Permission{}, ErrNotFound
		}
		return db.Permission{}, err
	}
	return perm, nil
}

func (s *PermissionService) Revoke(ctx context.Context, userID uuid.UUID, permissionID *uuid.UUID, code *string) error {
	perm, err := s.resolvePermission(ctx, permissionID, code)
	if err != nil {
		return err
	}
	return s.q.RevokePermissionFromUser(ctx, db.RevokePermissionFromUserParams{
		UserID:       userID,
		PermissionID: perm.ID,
	})
}

func (s *PermissionService) ListForUser(ctx context.Context, userID uuid.UUID) ([]db.Permission, error) {
	return s.q.ListUserPermissions(ctx, userID)
}

// ReplaceForUser sets the user's permissions to exactly the supplied set of codes.
// Codes that don't resolve to a row are silently ignored (the request errors out).
// NOTE: this is not transactional across the revoke + grant pair; if the process
// dies mid-way, a partial state can remain. For high-stakes deployments wrap the
// two queries in an explicit pgx.Tx.
func (s *PermissionService) ReplaceForUser(ctx context.Context, userID uuid.UUID, codes []string) ([]db.Permission, error) {
	// Resolve every code first so we fail before mutating anything.
	resolved := make([]db.Permission, 0, len(codes))
	for _, raw := range codes {
		code := strings.TrimSpace(raw)
		if code == "" {
			continue
		}
		p, err := s.q.GetPermissionByCode(ctx, code)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPermissionNotFound
		}
		if err != nil {
			return nil, err
		}
		resolved = append(resolved, p)
	}

	if err := s.q.RevokeAllPermissionsFromUser(ctx, userID); err != nil {
		return nil, err
	}
	for _, p := range resolved {
		if err := s.q.GrantPermissionToUser(ctx, db.GrantPermissionToUserParams{
			UserID:       userID,
			PermissionID: p.ID,
		}); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23503" {
				return nil, ErrNotFound
			}
			return nil, err
		}
	}
	return s.q.ListUserPermissions(ctx, userID)
}

func (s *PermissionService) resolvePermission(ctx context.Context, id *uuid.UUID, code *string) (db.Permission, error) {
	switch {
	case id != nil:
		return s.GetByID(ctx, *id)
	case code != nil && strings.TrimSpace(*code) != "":
		return s.GetByCode(ctx, *code)
	default:
		return db.Permission{}, ErrPermissionNotFound
	}
}

func mapPermissionViolation(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "permissions_code_key" {
		return ErrPermissionCodeTaken
	}
	return err
}
