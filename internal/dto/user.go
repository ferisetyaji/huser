package dto

import (
	"time"

	"github.com/equal/huser/internal/db"
	"github.com/google/uuid"
)

type CreateUserRequest struct {
	Email    string `json:"email"    vd:"email,maxlen:255"`
	Username string `json:"username" vd:"len($) >= 3 && len($) <= 100"`
	FullName string `json:"full_name" vd:"len($) >= 1 && len($) <= 255"`
	Password string `json:"password" vd:"len($) >= 8 && len($) <= 72"`
	Role     string `json:"role"`
}

type UpdateUserRequest struct {
	Email    *string `json:"email,omitempty"`
	Username *string `json:"username,omitempty"`
	FullName *string `json:"full_name,omitempty"`
	Role     *string `json:"role,omitempty"`
	IsActive *bool   `json:"is_active,omitempty"`
}

type UpdatePasswordRequest struct {
	Password string `json:"password" vd:"len($) >= 8 && len($) <= 72"`
}

type ListUsersQuery struct {
	Page  int32 `query:"page"`
	Limit int32 `query:"limit"`
}

type UserResponse struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	Username  string    `json:"username"`
	FullName  string    `json:"full_name"`
	Role      string    `json:"role"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ListUsersResponse struct {
	Items []UserResponse `json:"items"`
	Total int64          `json:"total"`
	Page  int32          `json:"page"`
	Limit int32          `json:"limit"`
}

func ToUserResponse(u db.User) UserResponse {
	return UserResponse{
		ID:        u.ID,
		Email:     u.Email,
		Username:  u.Username,
		FullName:  u.FullName,
		Role:      u.Role,
		IsActive:  u.IsActive,
		CreatedAt: u.CreatedAt.Time,
		UpdatedAt: u.UpdatedAt.Time,
	}
}

func ToUserResponses(users []db.User) []UserResponse {
	out := make([]UserResponse, 0, len(users))
	for _, u := range users {
		out = append(out, ToUserResponse(u))
	}
	return out
}
