package dto

import (
	"time"

	"github.com/equal/huser/internal/db"
	"github.com/google/uuid"
)

type CreatePermissionRequest struct {
	Code        string `json:"code"        vd:"len($) >= 1 && len($) <= 100"`
	Description string `json:"description"`
}

type UpdatePermissionRequest struct {
	Code        *string `json:"code,omitempty"`
	Description *string `json:"description,omitempty"`
}

type ListPermissionsQuery struct {
	Page  int32 `query:"page"`
	Limit int32 `query:"limit"`
}

type PermissionResponse struct {
	ID          uuid.UUID `json:"id"`
	Code        string    `json:"code"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ListPermissionsResponse struct {
	Items []PermissionResponse `json:"items"`
	Total int64                `json:"total"`
	Page  int32                `json:"page"`
	Limit int32                `json:"limit"`
}

type GrantPermissionRequest struct {
	// Either PermissionID or Code must be provided.
	PermissionID *uuid.UUID `json:"permission_id,omitempty"`
	Code         *string    `json:"code,omitempty"`
}

type ReplaceUserPermissionsRequest struct {
	// Codes is the full desired set; existing grants not in this list are revoked.
	Codes []string `json:"codes"`
}

func ToPermissionResponse(p db.Permission) PermissionResponse {
	return PermissionResponse{
		ID:          p.ID,
		Code:        p.Code,
		Description: p.Description,
		CreatedAt:   p.CreatedAt.Time,
		UpdatedAt:   p.UpdatedAt.Time,
	}
}

func ToPermissionResponses(items []db.Permission) []PermissionResponse {
	out := make([]PermissionResponse, 0, len(items))
	for _, p := range items {
		out = append(out, ToPermissionResponse(p))
	}
	return out
}
