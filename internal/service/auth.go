package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/equal/huser/internal/auth"
	"github.com/equal/huser/internal/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserInactive       = errors.New("user is inactive")
)

type AuthService struct {
	q  db.Querier
	jm *auth.Manager
}

func NewAuthService(q db.Querier, jm *auth.Manager) *AuthService {
	return &AuthService{q: q, jm: jm}
}

type TokenPair struct {
	AccessToken      string
	AccessExpiresAt  time.Time
	RefreshToken     string
	RefreshExpiresAt time.Time
	User             db.User
	Permissions      []string
}

func (s *AuthService) Login(ctx context.Context, email, password string) (TokenPair, error) {
	u, err := s.q.GetUserByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if errors.Is(err, pgx.ErrNoRows) {
		return TokenPair{}, ErrInvalidCredentials
	}
	if err != nil {
		return TokenPair{}, err
	}
	if !u.IsActive {
		return TokenPair{}, ErrUserInactive
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return TokenPair{}, ErrInvalidCredentials
	}
	return s.issuePair(ctx, u)
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (TokenPair, error) {
	claims, err := s.jm.Parse(refreshToken, auth.RefreshToken)
	if err != nil {
		return TokenPair{}, err
	}
	uid, err := uuid.Parse(claims.Subject)
	if err != nil {
		return TokenPair{}, auth.ErrInvalidToken
	}
	u, err := s.q.GetUserByID(ctx, uid)
	if errors.Is(err, pgx.ErrNoRows) {
		return TokenPair{}, ErrNotFound
	}
	if err != nil {
		return TokenPair{}, err
	}
	if !u.IsActive {
		return TokenPair{}, ErrUserInactive
	}
	return s.issuePair(ctx, u)
}

func (s *AuthService) issuePair(ctx context.Context, u db.User) (TokenPair, error) {
	perms, err := s.q.ListUserPermissionCodes(ctx, u.ID)
	if err != nil {
		return TokenPair{}, err
	}
	access, accessExp, err := s.jm.Issue(u.ID, u.Role, perms, auth.AccessToken)
	if err != nil {
		return TokenPair{}, err
	}
	refresh, refreshExp, err := s.jm.Issue(u.ID, u.Role, nil, auth.RefreshToken)
	if err != nil {
		return TokenPair{}, err
	}
	return TokenPair{
		AccessToken:      access,
		AccessExpiresAt:  accessExp,
		RefreshToken:     refresh,
		RefreshExpiresAt: refreshExp,
		User:             u,
		Permissions:      perms,
	}, nil
}
