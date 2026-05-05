package httpx

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
)

type ErrorBody struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

func OK(c *app.RequestContext, data any) {
	c.JSON(200, utils.H{"data": data})
}

func Created(c *app.RequestContext, data any) {
	c.JSON(201, utils.H{"data": data})
}

func NoContent(c *app.RequestContext) {
	c.Status(204)
}

func Error(c *app.RequestContext, status int, code, msg string) {
	c.JSON(status, ErrorBody{Error: code, Message: msg})
	c.Abort()
}

// Recover converts panics into 500 responses.
func Recover(_ context.Context, c *app.RequestContext) {
	defer func() {
		if r := recover(); r != nil {
			Error(c, 500, "internal_error", "unexpected error")
		}
	}()
	c.Next(context.Background())
}
