package handler

import (
	"context"
	"errors"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/equal/huser/internal/dto"
	"github.com/equal/huser/internal/httpx"
	"github.com/equal/huser/internal/service"
	"github.com/google/uuid"
)

type UserHandler struct {
	svc          *service.UserService
	defaultLimit int32
	maxLimit     int32
}

func NewUserHandler(svc *service.UserService, defaultLimit, maxLimit int32) *UserHandler {
	return &UserHandler{svc: svc, defaultLimit: defaultLimit, maxLimit: maxLimit}
}

func (h *UserHandler) Create(ctx context.Context, c *app.RequestContext) {
	var req dto.CreateUserRequest
	if err := c.BindAndValidate(&req); err != nil {
		httpx.Error(c, 400, "invalid_request", err.Error())
		return
	}

	u, err := h.svc.Create(ctx, service.CreateUserInput{
		Email:    req.Email,
		Username: req.Username,
		FullName: req.FullName,
		Password: req.Password,
		Role:     req.Role,
	})
	if err != nil {
		switch {
		case errors.Is(err, service.ErrEmailTaken):
			httpx.Error(c, 409, "email_taken", err.Error())
		case errors.Is(err, service.ErrUsernameTaken):
			httpx.Error(c, 409, "username_taken", err.Error())
		default:
			httpx.Error(c, 500, "internal_error", err.Error())
		}
		return
	}
	httpx.Created(c, dto.ToUserResponse(u))
}

func (h *UserHandler) Get(ctx context.Context, c *app.RequestContext) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	u, err := h.svc.GetByID(ctx, id)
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

func (h *UserHandler) List(ctx context.Context, c *app.RequestContext) {
	var q dto.ListUsersQuery
	_ = c.BindQuery(&q)

	if q.Page < 1 {
		q.Page = 1
	}
	if q.Limit <= 0 {
		q.Limit = h.defaultLimit
	}
	if q.Limit > h.maxLimit {
		q.Limit = h.maxLimit
	}

	users, total, err := h.svc.List(ctx, q.Page, q.Limit)
	if err != nil {
		httpx.Error(c, 500, "internal_error", err.Error())
		return
	}

	httpx.OK(c, dto.ListUsersResponse{
		Items: dto.ToUserResponses(users),
		Total: total,
		Page:  q.Page,
		Limit: q.Limit,
	})
}

func (h *UserHandler) Update(ctx context.Context, c *app.RequestContext) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req dto.UpdateUserRequest
	if err := c.BindAndValidate(&req); err != nil {
		httpx.Error(c, 400, "invalid_request", err.Error())
		return
	}
	u, err := h.svc.Update(ctx, id, service.UpdateUserInput{
		Email:    req.Email,
		Username: req.Username,
		FullName: req.FullName,
		Role:     req.Role,
		IsActive: req.IsActive,
	})
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNotFound):
			httpx.Error(c, 404, "not_found", "user not found")
		case errors.Is(err, service.ErrEmailTaken):
			httpx.Error(c, 409, "email_taken", err.Error())
		case errors.Is(err, service.ErrUsernameTaken):
			httpx.Error(c, 409, "username_taken", err.Error())
		default:
			httpx.Error(c, 500, "internal_error", err.Error())
		}
		return
	}
	httpx.OK(c, dto.ToUserResponse(u))
}

func (h *UserHandler) UpdatePassword(ctx context.Context, c *app.RequestContext) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req dto.UpdatePasswordRequest
	if err := c.BindAndValidate(&req); err != nil {
		httpx.Error(c, 400, "invalid_request", err.Error())
		return
	}
	if err := h.svc.UpdatePassword(ctx, id, req.Password); err != nil {
		httpx.Error(c, 500, "internal_error", err.Error())
		return
	}
	httpx.NoContent(c)
}

func (h *UserHandler) Delete(ctx context.Context, c *app.RequestContext) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := h.svc.Delete(ctx, id); err != nil {
		httpx.Error(c, 500, "internal_error", err.Error())
		return
	}
	httpx.NoContent(c)
}

func parseID(c *app.RequestContext) (uuid.UUID, bool) {
	raw := c.Param("id")
	id, err := uuid.Parse(raw)
	if err != nil {
		httpx.Error(c, 400, "invalid_id", "id must be a valid UUID")
		return uuid.Nil, false
	}
	return id, true
}
