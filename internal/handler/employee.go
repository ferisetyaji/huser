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

type EmployeeHandler struct {
	svc          *service.EmployeeService
	defaultLimit int32
	maxLimit     int32
}

func NewEmployeeHandler(svc *service.EmployeeService, defaultLimit, maxLimit int32) *EmployeeHandler {
	return &EmployeeHandler{svc: svc, defaultLimit: defaultLimit, maxLimit: maxLimit}
}

func (h *EmployeeHandler) Create(ctx context.Context, c *app.RequestContext) {
	var req dto.CreateEmployeeRequest
	if err := c.BindAndValidate(&req); err != nil {
		httpx.Error(c, 400, "invalid_request", err.Error())
		return
	}

	e, err := h.svc.Create(ctx, service.CreateEmployeeInput{
		UserID:       req.UserID,
		EmployeeCode: req.EmployeeCode,
		Department:   req.Department,
		Position:     req.Position,
		Phone:        req.Phone,
		Address:      req.Address,
		HireDate:     req.HireDate,
		Salary:       req.Salary,
	})
	if err != nil {
		switch {
		case errors.Is(err, service.ErrEmployeeUserNotFound):
			httpx.Error(c, 404, "user_not_found", "user does not exist")
		case errors.Is(err, service.ErrEmployeeCodeTaken):
			httpx.Error(c, 409, "employee_code_taken", err.Error())
		case errors.Is(err, service.ErrEmployeeUserTaken):
			httpx.Error(c, 409, "user_already_employee", err.Error())
		case errors.Is(err, service.ErrEmployeeInvalidHireDate):
			httpx.Error(c, 400, "invalid_hire_date", err.Error())
		default:
			httpx.Error(c, 500, "internal_error", err.Error())
		}
		return
	}
	httpx.Created(c, dto.ToEmployeeResponse(e))
}

func (h *EmployeeHandler) Get(ctx context.Context, c *app.RequestContext) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	e, err := h.svc.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, service.ErrEmployeeNotFound) {
			httpx.Error(c, 404, "not_found", "employee not found")
			return
		}
		httpx.Error(c, 500, "internal_error", err.Error())
		return
	}
	httpx.OK(c, dto.ToEmployeeResponse(e))
}

func (h *EmployeeHandler) GetByUserID(ctx context.Context, c *app.RequestContext) {
	raw := c.Param("userId")
	userID, err := uuid.Parse(raw)
	if err != nil {
		httpx.Error(c, 400, "invalid_id", "userId must be a valid UUID")
		return
	}
	e, err := h.svc.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, service.ErrEmployeeNotFound) {
			httpx.Error(c, 404, "not_found", "employee not found for user")
			return
		}
		httpx.Error(c, 500, "internal_error", err.Error())
		return
	}
	httpx.OK(c, dto.ToEmployeeResponse(e))
}

func (h *EmployeeHandler) List(ctx context.Context, c *app.RequestContext) {
	var q dto.ListEmployeesQuery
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

	httpx.OK(c, dto.ListEmployeesResponse{
		Items: dto.ToEmployeeResponses(items),
		Total: total,
		Page:  q.Page,
		Limit: q.Limit,
	})
}

func (h *EmployeeHandler) Update(ctx context.Context, c *app.RequestContext) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req dto.UpdateEmployeeRequest
	if err := c.BindAndValidate(&req); err != nil {
		httpx.Error(c, 400, "invalid_request", err.Error())
		return
	}
	e, err := h.svc.Update(ctx, id, service.UpdateEmployeeInput{
		EmployeeCode: req.EmployeeCode,
		Department:   req.Department,
		Position:     req.Position,
		Phone:        req.Phone,
		Address:      req.Address,
		HireDate:     req.HireDate,
		Salary:       req.Salary,
		IsActive:     req.IsActive,
	})
	if err != nil {
		switch {
		case errors.Is(err, service.ErrEmployeeNotFound):
			httpx.Error(c, 404, "not_found", "employee not found")
		case errors.Is(err, service.ErrEmployeeCodeTaken):
			httpx.Error(c, 409, "employee_code_taken", err.Error())
		case errors.Is(err, service.ErrEmployeeInvalidHireDate):
			httpx.Error(c, 400, "invalid_hire_date", err.Error())
		default:
			httpx.Error(c, 500, "internal_error", err.Error())
		}
		return
	}
	httpx.OK(c, dto.ToEmployeeResponse(e))
}

func (h *EmployeeHandler) Delete(ctx context.Context, c *app.RequestContext) {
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
