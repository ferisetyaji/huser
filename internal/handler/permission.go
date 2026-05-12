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

type PermissionHandler struct {
	svc          *service.PermissionService
	defaultLimit int32
	maxLimit     int32
}

func NewPermissionHandler(svc *service.PermissionService, defaultLimit, maxLimit int32) *PermissionHandler {
	return &PermissionHandler{svc: svc, defaultLimit: defaultLimit, maxLimit: maxLimit}
}

func (h *PermissionHandler) Create(ctx context.Context, c *app.RequestContext) {
	var req dto.CreatePermissionRequest
	if err := c.BindAndValidate(&req); err != nil {
		httpx.Error(c, 400, "invalid_request", err.Error())
		return
	}
	p, err := h.svc.Create(ctx, service.CreatePermissionInput{
		Code:        req.Code,
		Description: req.Description,
	})
	if err != nil {
		mapPermissionError(c, err)
		return
	}
	httpx.Created(c, dto.ToPermissionResponse(p))
}

func (h *PermissionHandler) Get(ctx context.Context, c *app.RequestContext) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	p, err := h.svc.GetByID(ctx, id)
	if err != nil {
		mapPermissionError(c, err)
		return
	}
	httpx.OK(c, dto.ToPermissionResponse(p))
}

func (h *PermissionHandler) List(ctx context.Context, c *app.RequestContext) {
	var q dto.ListPermissionsQuery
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

	items, total, err := h.svc.List(ctx, q.Page, q.Limit)
	if err != nil {
		httpx.Error(c, 500, "internal_error", err.Error())
		return
	}

	httpx.OK(c, dto.ListPermissionsResponse{
		Items: dto.ToPermissionResponses(items),
		Total: total,
		Page:  q.Page,
		Limit: q.Limit,
	})
}

func (h *PermissionHandler) Update(ctx context.Context, c *app.RequestContext) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req dto.UpdatePermissionRequest
	if err := c.BindAndValidate(&req); err != nil {
		httpx.Error(c, 400, "invalid_request", err.Error())
		return
	}
	p, err := h.svc.Update(ctx, id, service.UpdatePermissionInput{
		Code:        req.Code,
		Description: req.Description,
	})
	if err != nil {
		mapPermissionError(c, err)
		return
	}
	httpx.OK(c, dto.ToPermissionResponse(p))
}

func (h *PermissionHandler) Delete(ctx context.Context, c *app.RequestContext) {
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

// --- user_permissions ---

func (h *PermissionHandler) ListForUser(ctx context.Context, c *app.RequestContext) {
	userID, ok := parseID(c)
	if !ok {
		return
	}
	items, err := h.svc.ListForUser(ctx, userID)
	if err != nil {
		httpx.Error(c, 500, "internal_error", err.Error())
		return
	}
	httpx.OK(c, dto.ListPermissionsResponse{
		Items: dto.ToPermissionResponses(items),
		Total: int64(len(items)),
		Page:  1,
		Limit: int32(len(items)),
	})
}

func (h *PermissionHandler) GrantToUser(ctx context.Context, c *app.RequestContext) {
	userID, ok := parseID(c)
	if !ok {
		return
	}
	var req dto.GrantPermissionRequest
	if err := c.BindAndValidate(&req); err != nil {
		httpx.Error(c, 400, "invalid_request", err.Error())
		return
	}
	p, err := h.svc.Grant(ctx, userID, req.PermissionID, req.Code)
	if err != nil {
		mapPermissionError(c, err)
		return
	}
	httpx.Created(c, dto.ToPermissionResponse(p))
}

func (h *PermissionHandler) RevokeFromUser(ctx context.Context, c *app.RequestContext) {
	userID, ok := parseID(c)
	if !ok {
		return
	}
	raw := c.Param("permissionId")
	permID, err := uuid.Parse(raw)
	if err != nil {
		httpx.Error(c, 400, "invalid_id", "permissionId must be a valid UUID")
		return
	}
	if err := h.svc.Revoke(ctx, userID, &permID, nil); err != nil {
		mapPermissionError(c, err)
		return
	}
	httpx.NoContent(c)
}

func (h *PermissionHandler) ReplaceForUser(ctx context.Context, c *app.RequestContext) {
	userID, ok := parseID(c)
	if !ok {
		return
	}
	var req dto.ReplaceUserPermissionsRequest
	if err := c.BindAndValidate(&req); err != nil {
		httpx.Error(c, 400, "invalid_request", err.Error())
		return
	}
	items, err := h.svc.ReplaceForUser(ctx, userID, req.Codes)
	if err != nil {
		mapPermissionError(c, err)
		return
	}
	httpx.OK(c, dto.ListPermissionsResponse{
		Items: dto.ToPermissionResponses(items),
		Total: int64(len(items)),
		Page:  1,
		Limit: int32(len(items)),
	})
}

func mapPermissionError(c *app.RequestContext, err error) {
	switch {
	case errors.Is(err, service.ErrPermissionNotFound):
		httpx.Error(c, 404, "not_found", "permission not found")
	case errors.Is(err, service.ErrPermissionCodeTaken):
		httpx.Error(c, 409, "code_taken", err.Error())
	case errors.Is(err, service.ErrNotFound):
		httpx.Error(c, 404, "user_not_found", "user not found")
	default:
		httpx.Error(c, 500, "internal_error", err.Error())
	}
}
