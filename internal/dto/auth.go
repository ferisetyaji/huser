package dto

import (
	"time"

	"github.com/equal/huser/internal/service"
)

type LoginRequest struct {
	Email    string `json:"email"    vd:"email,maxlen:255"`
	Password string `json:"password" vd:"len($) >= 8 && len($) <= 72"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" vd:"len($) > 0"`
}

type TokenResponse struct {
	AccessToken      string       `json:"access_token"`
	AccessExpiresAt  time.Time    `json:"access_expires_at"`
	RefreshToken     string       `json:"refresh_token"`
	RefreshExpiresAt time.Time    `json:"refresh_expires_at"`
	TokenType        string       `json:"token_type"`
	User             UserResponse `json:"user"`
	Permissions      []string     `json:"permissions"`
}

func ToTokenResponse(p service.TokenPair) TokenResponse {
	perms := p.Permissions
	if perms == nil {
		perms = []string{}
	}
	return TokenResponse{
		AccessToken:      p.AccessToken,
		AccessExpiresAt:  p.AccessExpiresAt,
		RefreshToken:     p.RefreshToken,
		RefreshExpiresAt: p.RefreshExpiresAt,
		TokenType:        "Bearer",
		User:             ToUserResponse(p.User),
		Permissions:      perms,
	}
}
