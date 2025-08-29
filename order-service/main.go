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
	"log_trace_demo/order-service/handler"
	"log_trace_demo/order-service/service"
)

func main() {
	configPath := ""
	flag.StringVar(&configPath, "config", "config.yaml", "config file example: /order-service/config.yaml")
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
	//if err := utils.SyncTables(db, &models.Order{}, &models.OrderItem{}); err != nil {
	//	log.Fatalf("Failed to sync tables: %v", err)
	//}

	// 初始化Redis
	rdb, err := utils.InitRedis(cfg.Redis)
	if err != nil {
		log.Fatalf("Failed to init redis: %v", err)
	}
	redisClient := utils.NewRedisClient(rdb)

	// 初始化JWT工具
	jwtUtil := utils.NewJWTUtil(cfg.JWT.Secret, cfg.JWT.ExpireTime)

	// 创建订单服务
	orderService := service.NewOrderService(db, redisClient, cfg.Service.UserServiceHTTP, cfg.RPC.ProductService)

	// 创建消息队列服务
	queueService := service.NewQueueService(redisClient, cfg.Service.UserServiceHTTP, cfg.RPC.ProductService)

	// 启动消息队列消费者
	queueService.StartConsumer()

	// 启动RPC服务器
	go startRPCServer(orderService, cfg.RPC.OrderService)

	// 启动HTTP服务器
	startHTTPServer(orderService, jwtUtil, cfg.Server)

	// 关闭资源
	queueService.Close()
}

// startRPCServer 启动RPC服务器
func startRPCServer(orderService *service.OrderService, addr string) {
	s := server.NewServer()
	s.RegisterName("OrderService", orderService, "")

	log.Printf("Starting RPC server on %s", addr)
	if err := s.Serve("tcp", addr[4:]); err != nil { // 去掉 "tcp@" 前缀
		log.Fatalf("Failed to start RPC server: %v", err)
	}
}

// startHTTPServer 启动HTTP服务器
func startHTTPServer(orderService *service.OrderService, jwtUtil *utils.JWTUtil, serverCfg config.ServerConfig) {
	e := echo.New()

	// 中间件
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// 创建处理器
	orderHandler := handler.NewOrderHandler(orderService, jwtUtil)

	// 路由
	api := e.Group("/api/v1")

	// 需要认证的路由
	orders := api.Group("/orders")
	orders.Use(orderHandler.JWTMiddleware)
	orders.POST("", orderHandler.CreateOrder)            // 创建订单
	orders.GET("", orderHandler.GetOrderList)            // 获取订单列表
	orders.GET("/:id", orderHandler.GetOrder)            // 获取订单详情
	orders.POST("/:id/pay", orderHandler.PayOrder)       // 支付订单
	orders.POST("/:id/cancel", orderHandler.CancelOrder) // 取消订单

	// 管理员路由
	admin := api.Group("/admin")
	admin.Use(orderHandler.JWTMiddleware) // 这里应该添加管理员权限检查
	admin.PUT("/orders/status", orderHandler.UpdateOrderStatus)

	// 健康检查
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status":  "ok",
			"service": "order-service",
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
