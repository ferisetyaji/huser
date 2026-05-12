package main

import (
	"context"
	"log"
	"time"

	hzserver "github.com/cloudwego/hertz/pkg/app/server"
	"github.com/equal/huser/internal/auth"
	"github.com/equal/huser/internal/config"
	"github.com/equal/huser/internal/db"
	"github.com/equal/huser/internal/handler"
	"github.com/equal/huser/internal/server"
	"github.com/equal/huser/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("ping db: %v", err)
	}

	queries := db.New(pool)
	jwtMgr := auth.NewManager(cfg.JWTSecret, cfg.JWTIssuer, cfg.JWTAccessTTL, cfg.JWTRefreshTTL)

	userSvc := service.NewUserService(queries, cfg.BcryptCost)
	authSvc := service.NewAuthService(queries, jwtMgr)
	employeeSvc := service.NewEmployeeService(queries)
	attendanceSvc := service.NewAttendanceService(queries)
	permissionSvc := service.NewPermissionService(queries)

	userHandler := handler.NewUserHandler(userSvc, cfg.DefaultLimit, cfg.MaxLimit)
	authHandler := handler.NewAuthHandler(authSvc, userSvc)
	employeeHandler := handler.NewEmployeeHandler(employeeSvc, cfg.DefaultLimit, cfg.MaxLimit)
	attendanceHandler := handler.NewAttendanceHandler(attendanceSvc, cfg.DefaultLimit, cfg.MaxLimit)
	permissionHandler := handler.NewPermissionHandler(permissionSvc, cfg.DefaultLimit, cfg.MaxLimit)

	h := hzserver.Default(hzserver.WithHostPorts(cfg.HTTPAddr))
	server.Register(h, userHandler, authHandler, employeeHandler, attendanceHandler, permissionHandler, jwtMgr)

	log.Printf("listening on %s", cfg.HTTPAddr)
	h.Spin()
}
