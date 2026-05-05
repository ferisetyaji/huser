package server

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"
	hzserver "github.com/cloudwego/hertz/pkg/app/server"
	"github.com/equal/huser/internal/auth"
	"github.com/equal/huser/internal/handler"
)

func Register(h *hzserver.Hertz, userHandler *handler.UserHandler, authHandler *handler.AuthHandler, jm *auth.Manager) {
	h.GET("/healthz", func(_ context.Context, c *app.RequestContext) {
		c.JSON(200, map[string]string{"status": "ok"})
	})

	v1 := h.Group("/api/v1")
	{
		authGroup := v1.Group("/auth")
		authGroup.POST("/login", authHandler.Login)
		authGroup.POST("/refresh", authHandler.Refresh)
		authGroup.GET("/me", auth.Required(jm), authHandler.Me)

		// Registration is public; everything else requires a valid access token.
		v1.POST("/users", userHandler.Create)

		users := v1.Group("/users", auth.Required(jm))
		users.GET("", userHandler.List)
		users.GET("/:id", userHandler.Get)
		users.PATCH("/:id", auth.RequireRole("admin"), userHandler.Update)
		users.PUT("/:id/password", userHandler.UpdatePassword)
		users.DELETE("/:id", auth.RequireRole("admin"), userHandler.Delete)
	}
}
