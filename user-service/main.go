package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/smallnest/rpcx/server"

	"log_trace_demo/common/config"
	"log_trace_demo/common/utils"
	"log_trace_demo/user-service/handler"
	"log_trace_demo/user-service/service"
)

func main() {

	configPath := ""
	flag.StringVar(&configPath, "config", "config.yaml", "config file example: user-service/config.yaml")
	flag.Parse()
	// 加载配置
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化数据库
	db, err := utils.InitDB(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to init database: %v", err)
	}

	// 同步数据表
	//if err := utils.SyncTables(db, &models.User{}); err != nil {
	//	log.Fatalf("Failed to sync tables: %v", err)
	//}

	// 初始化JWT工具
	jwtUtil := utils.NewJWTUtil(cfg.JWT.Secret, cfg.JWT.ExpireTime)

	// 创建服务
	userService := service.NewUserService(db, jwtUtil)

	// 启动RPC服务器
	go startRPCServer(userService, cfg.RPC.UserService)

	// 启动HTTP服务器
	startHTTPServer(userService, jwtUtil, cfg.Server)
}

// startRPCServer 启动RPC服务器
func startRPCServer(userService *service.UserService, addr string) {
	s := server.NewServer()
	s.RegisterName("UserService", userService, "")

	log.Printf("Starting RPC server on %s", addr)
	if err := s.Serve("tcp", addr[4:]); err != nil { // 去掉 "tcp@" 前缀
		log.Fatalf("Failed to start RPC server: %v", err)
	}
}

// startHTTPServer 启动HTTP服务器
func startHTTPServer(userService *service.UserService, jwtUtil *utils.JWTUtil, serverCfg config.ServerConfig) {
	e := echo.New()

	// 中间件
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// 创建处理器
	userHandler := handler.NewUserHandler(userService, jwtUtil)

	// 路由
	api := e.Group("/api/v1")

	// 公开路由
	api.POST("/users/register", userHandler.Register)
	api.POST("/users/login", userHandler.Login)

	// 需要认证的路由
	auth := api.Group("/users")
	auth.Use(userHandler.JWTMiddleware)
	auth.GET("/profile", userHandler.GetProfile)
	auth.GET("/balance", userHandler.GetBalance)

	// 管理员路由
	admin := api.Group("/admin")
	admin.Use(userHandler.JWTMiddleware) // 这里应该添加管理员权限检查
	admin.PUT("/users/balance", userHandler.UpdateBalance)
	admin.GET("/users/:id", userHandler.GetUserByID)

	// 健康检查
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status":  "ok",
			"service": "user-service",
		})
	})

	// 启动服务器
	addr := serverCfg.Host + ":" + serverCfg.Port
	log.Printf("Starting HTTP server on %s", addr)

	// 优雅关闭
	go func() {
		if err := e.Start(addr); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start HTTP server: %v", err)
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// 优雅关闭，最多等待30秒
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := e.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
