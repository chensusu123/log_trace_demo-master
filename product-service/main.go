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
	"log_trace_demo/product-service/handler"
	"log_trace_demo/product-service/service"
)

func main() {
	// 加载配置
	configPath := ""
	flag.StringVar(&configPath, "config", "config.yaml", "config file example: ./product-service/config.yaml")
	flag.Parse()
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
	//if err := utils.SyncTables(db, &models.Product{}, &models.Category{}); err != nil {
	//	log.Fatalf("Failed to sync tables: %v", err)
	//}

	// 创建服务
	productService := service.NewProductService(db)

	// 启动RPC服务器
	go startRPCServer(productService, cfg.RPC.ProductService)

	// 启动HTTP服务器
	startHTTPServer(productService, cfg.Server)
}

// startRPCServer 启动RPC服务器
func startRPCServer(productService *service.ProductService, addr string) {
	s := server.NewServer()
	s.RegisterName("ProductService", productService, "")

	log.Printf("Starting RPC server on %s", addr)
	if err := s.Serve("tcp", addr[4:]); err != nil { // 去掉 "tcp@" 前缀
		log.Fatalf("Failed to start RPC server: %v", err)
	}
}

// startHTTPServer 启动HTTP服务器
func startHTTPServer(productService *service.ProductService, serverCfg config.ServerConfig) {
	e := echo.New()

	// 中间件
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// 创建处理器
	productHandler := handler.NewProductHandler(productService)

	// 路由
	api := e.Group("/api/v1")

	// 商品相关路由
	products := api.Group("/products")
	products.POST("", productHandler.CreateProduct)          // 创建商品
	products.PUT("/:id", productHandler.UpdateProduct)       // 更新商品
	products.GET("/:id", productHandler.GetProduct)          // 获取商品详情
	products.GET("", productHandler.GetProductList)          // 获取商品列表
	products.GET("/:id/stock", productHandler.GetStock)      // 获取库存
	products.POST("/stock/check", productHandler.CheckStock) // 检查库存
	products.PUT("/stock", productHandler.UpdateStock)       // 更新库存

	// 健康检查
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status":  "ok",
			"service": "product-service",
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
