package handler

import (
	"context"
	"errors"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/equal/huser/internal/auth"
	"github.com/equal/huser/internal/dto"
	"github.com/equal/huser/internal/httpx"
	"github.com/equal/huser/internal/service"
)

type AuthHandler struct {
	svc     *service.AuthService
	userSvc *service.UserService
}

func NewAuthHandler(svc *service.AuthService, userSvc *service.UserService) *AuthHandler {
	return &AuthHandler{svc: svc, userSvc: userSvc}
}

func (h *AuthHandler) Login(ctx context.Context, c *app.RequestContext) {
	var req dto.LoginRequest
	if err := c.BindAndValidate(&req); err != nil {
		httpx.Error(c, 400, "invalid_request", err.Error())
		return
	}
	pair, err := h.svc.Login(ctx, req.Email, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidCredentials):
			httpx.Error(c, 401, "invalid_credentials", "email or password is incorrect")
		case errors.Is(err, service.ErrUserInactive):
			httpx.Error(c, 403, "user_inactive", "user is inactive")
		default:
			httpx.Error(c, 500, "internal_error", err.Error())
		}
		return
	}
	httpx.OK(c, dto.ToTokenResponse(pair))
}

func (h *AuthHandler) Refresh(ctx context.Context, c *app.RequestContext) {
	var req dto.RefreshRequest
	if err := c.BindAndValidate(&req); err != nil {
		httpx.Error(c, 400, "invalid_request", err.Error())
		return
	}
	pair, err := h.svc.Refresh(ctx, req.RefreshToken)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrExpiredToken):
			httpx.Error(c, 401, "token_expired", "refresh token expired")
		case errors.Is(err, auth.ErrInvalidToken), errors.Is(err, auth.ErrWrongType):
			httpx.Error(c, 401, "invalid_token", "invalid refresh token")
		case errors.Is(err, service.ErrNotFound):
			httpx.Error(c, 401, "invalid_token", "user no longer exists")
		case errors.Is(err, service.ErrUserInactive):
			httpx.Error(c, 403, "user_inactive", "user is inactive")
		default:
			httpx.Error(c, 500, "internal_error", err.Error())
		}
		return
	}
	httpx.OK(c, dto.ToTokenResponse(pair))
}

func (h *AuthHandler) Me(ctx context.Context, c *app.RequestContext) {
	id, ok := auth.UserID(c)
	if !ok {
		httpx.Error(c, 401, "unauthorized", "missing identity")
		return
	}
	u, err := h.userSvc.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			httpx.Error(c, 404, "not_found", "user not found")
			return
		}
		httpx.Error(c, 500, "internal_error", err.Error())
		return
	}
	httpx.OK(c, dto.ToUserResponse(u))
}
