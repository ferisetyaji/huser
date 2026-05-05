package auth

import (
	"context"
	"errors"
	"strings"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/equal/huser/internal/httpx"
	"github.com/google/uuid"
)

type ctxKey string

const (
	ctxUserID ctxKey = "auth.user_id"
	ctxRole   ctxKey = "auth.role"
)

func Required(m *Manager) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		raw := bearerToken(c)
		if raw == "" {
			httpx.Error(c, 401, "unauthorized", "missing bearer token")
			return
		}
		claims, err := m.Parse(raw, AccessToken)
		if err != nil {
			switch {
			case errors.Is(err, ErrExpiredToken):
				httpx.Error(c, 401, "token_expired", "access token expired")
			case errors.Is(err, ErrWrongType):
				httpx.Error(c, 401, "invalid_token", "wrong token type")
			default:
				httpx.Error(c, 401, "invalid_token", "invalid access token")
			}
			return
		}
		uid, err := uuid.Parse(claims.Subject)
		if err != nil {
			httpx.Error(c, 401, "invalid_token", "invalid subject")
			return
		}
		c.Set(string(ctxUserID), uid)
		c.Set(string(ctxRole), claims.Role)
	}
}

func RequireRole(roles ...string) app.HandlerFunc {
	allowed := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}
	return func(ctx context.Context, c *app.RequestContext) {
		role, _ := UserRole(c)
		if _, ok := allowed[role]; !ok {
			httpx.Error(c, 403, "forbidden", "insufficient role")
			return
		}
	}
}

func UserID(c *app.RequestContext) (uuid.UUID, bool) {
	v, ok := c.Get(string(ctxUserID))
	if !ok {
		return uuid.Nil, false
	}
	id, ok := v.(uuid.UUID)
	return id, ok
}

func UserRole(c *app.RequestContext) (string, bool) {
	v, ok := c.Get(string(ctxRole))
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}

func bearerToken(c *app.RequestContext) string {
	h := string(c.GetHeader("Authorization"))
	if h == "" {
		return ""
	}
	const prefix = "Bearer "
	if len(h) <= len(prefix) || !strings.EqualFold(h[:len(prefix)], prefix) {
		return ""
	}
	return strings.TrimSpace(h[len(prefix):])
}
