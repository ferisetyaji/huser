package handler

import (
	"context"
	"errors"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/equal/huser/internal/auth"
	"github.com/equal/huser/internal/dto"
	"github.com/equal/huser/internal/httpx"
	"github.com/equal/huser/internal/service"
	"github.com/google/uuid"
)

type AttendanceHandler struct {
	svc          *service.AttendanceService
	defaultLimit int32
	maxLimit     int32
}

func NewAttendanceHandler(svc *service.AttendanceService, defaultLimit, maxLimit int32) *AttendanceHandler {
	return &AttendanceHandler{svc: svc, defaultLimit: defaultLimit, maxLimit: maxLimit}
}

func (h *AttendanceHandler) Create(ctx context.Context, c *app.RequestContext) {
	var req dto.CreateAttendanceRequest
	if err := c.BindAndValidate(&req); err != nil {
		httpx.Error(c, 400, "invalid_request", err.Error())
		return
	}

	a, err := h.svc.Create(ctx, service.CreateAttendanceInput{
		EmployeeID: req.EmployeeID,
		Date:       req.Date,
		CheckIn:    req.CheckIn,
		CheckOut:   req.CheckOut,
		Status:     req.Status,
		Notes:      req.Notes,
	})
	if err != nil {
		mapAttendanceErr(c, err)
		return
	}
	httpx.Created(c, dto.ToAttendanceResponse(a))
}

func (h *AttendanceHandler) Get(ctx context.Context, c *app.RequestContext) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	a, err := h.svc.GetByID(ctx, id)
	if err != nil {
		mapAttendanceErr(c, err)
		return
	}
	httpx.OK(c, dto.ToAttendanceResponse(a))
}

func (h *AttendanceHandler) List(ctx context.Context, c *app.RequestContext) {
	page, limit := h.paging(c)
	items, total, err := h.svc.List(ctx, page, limit)
	if err != nil {
		httpx.Error(c, 500, "internal_error", err.Error())
		return
	}
	httpx.OK(c, dto.ListAttendancesResponse{
		Items: dto.ToAttendanceResponses(items),
		Total: total,
		Page:  page,
		Limit: limit,
	})
}

func (h *AttendanceHandler) ListByEmployee(ctx context.Context, c *app.RequestContext) {
	raw := c.Param("employeeId")
	employeeID, err := uuid.Parse(raw)
	if err != nil {
		httpx.Error(c, 400, "invalid_id", "employeeId must be a valid UUID")
		return
	}
	page, limit := h.paging(c)
	items, total, err := h.svc.ListByEmployee(ctx, employeeID, page, limit)
	if err != nil {
		httpx.Error(c, 500, "internal_error", err.Error())
		return
	}
	httpx.OK(c, dto.ListAttendancesResponse{
		Items: dto.ToAttendanceResponses(items),
		Total: total,
		Page:  page,
		Limit: limit,
	})
}

func (h *AttendanceHandler) ListMine(ctx context.Context, c *app.RequestContext) {
	userID, ok := auth.UserID(c)
	if !ok {
		httpx.Error(c, 401, "unauthorized", "missing identity")
		return
	}
	page, limit := h.paging(c)
	items, total, err := h.svc.ListByUserID(ctx, userID, page, limit)
	if err != nil {
		mapAttendanceErr(c, err)
		return
	}
	httpx.OK(c, dto.ListAttendancesResponse{
		Items: dto.ToAttendanceResponses(items),
		Total: total,
		Page:  page,
		Limit: limit,
	})
}

func (h *AttendanceHandler) CheckIn(ctx context.Context, c *app.RequestContext) {
	userID, ok := auth.UserID(c)
	if !ok {
		httpx.Error(c, 401, "unauthorized", "missing identity")
		return
	}
	a, err := h.svc.CheckInForUser(ctx, userID)
	if err != nil {
		mapAttendanceErr(c, err)
		return
	}
	httpx.OK(c, dto.ToAttendanceResponse(a))
}

func (h *AttendanceHandler) CheckOut(ctx context.Context, c *app.RequestContext) {
	userID, ok := auth.UserID(c)
	if !ok {
		httpx.Error(c, 401, "unauthorized", "missing identity")
		return
	}
	a, err := h.svc.CheckOutForUser(ctx, userID)
	if err != nil {
		mapAttendanceErr(c, err)
		return
	}
	httpx.OK(c, dto.ToAttendanceResponse(a))
}

func (h *AttendanceHandler) Update(ctx context.Context, c *app.RequestContext) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req dto.UpdateAttendanceRequest
	if err := c.BindAndValidate(&req); err != nil {
		httpx.Error(c, 400, "invalid_request", err.Error())
		return
	}
	a, err := h.svc.Update(ctx, id, service.UpdateAttendanceInput{
		CheckIn:  req.CheckIn,
		CheckOut: req.CheckOut,
		Status:   req.Status,
		Notes:    req.Notes,
	})
	if err != nil {
		mapAttendanceErr(c, err)
		return
	}
	httpx.OK(c, dto.ToAttendanceResponse(a))
}

func (h *AttendanceHandler) Delete(ctx context.Context, c *app.RequestContext) {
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

func (h *AttendanceHandler) paging(c *app.RequestContext) (int32, int32) {
	var q dto.ListAttendancesQuery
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
	return q.Page, q.Limit
}

func mapAttendanceErr(c *app.RequestContext, err error) {
	switch {
	case errors.Is(err, service.ErrAttendanceNotFound):
		httpx.Error(c, 404, "not_found", "attendance not found")
	case errors.Is(err, service.ErrEmployeeNotFound):
		httpx.Error(c, 404, "employee_not_found", "employee not found")
	case errors.Is(err, service.ErrAttendanceAlreadyExists):
		httpx.Error(c, 409, "attendance_exists", err.Error())
	case errors.Is(err, service.ErrAttendanceAlreadyCheckedIn):
		httpx.Error(c, 409, "already_checked_in", err.Error())
	case errors.Is(err, service.ErrAttendanceAlreadyCheckedOut):
		httpx.Error(c, 409, "already_checked_out", err.Error())
	case errors.Is(err, service.ErrAttendanceNotCheckedIn):
		httpx.Error(c, 409, "not_checked_in", err.Error())
	case errors.Is(err, service.ErrAttendanceInvalidDate):
		httpx.Error(c, 400, "invalid_date", err.Error())
	case errors.Is(err, service.ErrAttendanceInvalidStatus):
		httpx.Error(c, 400, "invalid_status", err.Error())
	default:
		httpx.Error(c, 500, "internal_error", err.Error())
	}
}
