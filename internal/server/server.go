package server

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"
	hzserver "github.com/cloudwego/hertz/pkg/app/server"
	"github.com/equal/huser/internal/auth"
	"github.com/equal/huser/internal/handler"
)

func Register(h *hzserver.Hertz, userHandler *handler.UserHandler, authHandler *handler.AuthHandler, employeeHandler *handler.EmployeeHandler, attendanceHandler *handler.AttendanceHandler, permissionHandler *handler.PermissionHandler, jm *auth.Manager) {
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

		// Permissions assigned to a specific user. Gated by the fine-grained
		// `permission.assign` permission so an operator without full admin can still
		// delegate access management to other admins.
		users.GET("/:id/permissions", permissionHandler.ListForUser)
		users.POST("/:id/permissions", auth.RequirePermission("permission.assign"), permissionHandler.GrantToUser)
		users.PUT("/:id/permissions", auth.RequirePermission("permission.assign"), permissionHandler.ReplaceForUser)
		users.DELETE("/:id/permissions/:permissionId", auth.RequirePermission("permission.assign"), permissionHandler.RevokeFromUser)

		employees := v1.Group("/employees", auth.Required(jm))
		employees.GET("", employeeHandler.List)
		employees.GET("/:id", employeeHandler.Get)
		employees.GET("/by-user/:userId", employeeHandler.GetByUserID)
		employees.POST("", auth.RequireRole("admin"), employeeHandler.Create)
		employees.PATCH("/:id", auth.RequireRole("admin"), employeeHandler.Update)
		employees.DELETE("/:id", auth.RequireRole("admin"), employeeHandler.Delete)

		attendances := v1.Group("/attendances", auth.Required(jm))
		attendances.POST("/check-in", attendanceHandler.CheckIn)
		attendances.POST("/check-out", attendanceHandler.CheckOut)
		attendances.GET("/me", attendanceHandler.ListMine)
		attendances.GET("", auth.RequireRole("admin"), attendanceHandler.List)
		attendances.GET("/by-employee/:employeeId", auth.RequireRole("admin"), attendanceHandler.ListByEmployee)
		attendances.GET("/:id", attendanceHandler.Get)
		attendances.POST("", auth.RequireRole("admin"), attendanceHandler.Create)
		attendances.PATCH("/:id", auth.RequireRole("admin"), attendanceHandler.Update)
		attendances.DELETE("/:id", auth.RequireRole("admin"), attendanceHandler.Delete)

		permissions := v1.Group("/permissions", auth.Required(jm))
		permissions.GET("", auth.RequirePermission("permission.read"), permissionHandler.List)
		permissions.GET("/:id", auth.RequirePermission("permission.read"), permissionHandler.Get)
		permissions.POST("", auth.RequirePermission("permission.write"), permissionHandler.Create)
		permissions.PATCH("/:id", auth.RequirePermission("permission.write"), permissionHandler.Update)
		permissions.DELETE("/:id", auth.RequirePermission("permission.delete"), permissionHandler.Delete)
	}
}
