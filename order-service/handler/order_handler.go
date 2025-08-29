package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/labstack/echo/v4"
	"log_trace_demo/common/models"
	"log_trace_demo/common/utils"
	"log_trace_demo/order-service/service"
)

// OrderHandler 订单处理器
type OrderHandler struct {
	orderService *service.OrderService
	jwt          *utils.JWTUtil
}

// NewOrderHandler 创建订单处理器
func NewOrderHandler(orderService *service.OrderService, jwt *utils.JWTUtil) *OrderHandler {
	return &OrderHandler{
		orderService: orderService,
		jwt:          jwt,
	}
}

// CreateOrder 创建订单
func (h *OrderHandler) CreateOrder(c echo.Context) error {
	userID := h.getUserIDFromContext(c)
	if userID == 0 {
		return c.JSON(http.StatusUnauthorized, models.ErrorResponse(401, "Unauthorized"))
	}

	var req models.OrderCreateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "Invalid request"))
	}

	// 设置用户ID
	req.UserID = userID

	// 基本验证
	if len(req.Items) == 0 {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "Order items are required"))
	}

	for _, item := range req.Items {
		if item.ProductID == 0 || item.Quantity <= 0 {
			return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "Invalid order item"))
		}
	}

	var reply models.OrderResponse
	if err := h.orderService.CreateOrder(c.Request().Context(), &req, &reply); err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, err.Error()))
	}

	return c.JSON(http.StatusOK, models.SuccessResponse(reply))
}

// GetOrder 获取订单详情
func (h *OrderHandler) GetOrder(c echo.Context) error {
	userID := h.getUserIDFromContext(c)
	if userID == 0 {
		return c.JSON(http.StatusUnauthorized, models.ErrorResponse(401, "Unauthorized"))
	}

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "Invalid order ID"))
	}

	var reply models.OrderResponse
	if err := h.orderService.GetOrder(c.Request().Context(), &id, &reply); err != nil {
		return c.JSON(http.StatusNotFound, models.ErrorResponse(404, err.Error()))
	}

	// 检查订单是否属于当前用户
	if reply.UserID != userID {
		return c.JSON(http.StatusForbidden, models.ErrorResponse(403, "Access denied"))
	}

	return c.JSON(http.StatusOK, models.SuccessResponse(reply))
}

// GetOrderList 获取订单列表
func (h *OrderHandler) GetOrderList(c echo.Context) error {
	userID := h.getUserIDFromContext(c)
	if userID == 0 {
		return c.JSON(http.StatusUnauthorized, models.ErrorResponse(401, "Unauthorized"))
	}

	var req models.OrderListRequest

	// 解析查询参数
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))
	status, _ := strconv.Atoi(c.QueryParam("status"))

	req.Page = page
	req.PageSize = pageSize
	req.UserID = userID // 只能查看自己的订单
	req.Status = status

	var reply models.OrderListPageResponse
	if err := h.orderService.GetOrderList(c.Request().Context(), &req, &reply); err != nil {
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse(500, err.Error()))
	}

	return c.JSON(http.StatusOK, models.SuccessResponse(reply))
}

// PayOrder 支付订单
func (h *OrderHandler) PayOrder(c echo.Context) error {
	userID := h.getUserIDFromContext(c)
	if userID == 0 {
		return c.JSON(http.StatusUnauthorized, models.ErrorResponse(401, "Unauthorized"))
	}

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "Invalid order ID"))
	}

	// 先检查订单是否属于当前用户
	var orderReply models.OrderResponse
	if err := h.orderService.GetOrder(c.Request().Context(), &id, &orderReply); err != nil {
		return c.JSON(http.StatusNotFound, models.ErrorResponse(404, err.Error()))
	}

	if orderReply.UserID != userID {
		return c.JSON(http.StatusForbidden, models.ErrorResponse(403, "Access denied"))
	}

	var result bool
	if err := h.orderService.PayOrder(c.Request().Context(), &id, &result); err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, err.Error()))
	}

	return c.JSON(http.StatusOK, models.SuccessResponse(map[string]bool{
		"success": result,
	}))
}

// CancelOrder 取消订单
func (h *OrderHandler) CancelOrder(c echo.Context) error {
	userID := h.getUserIDFromContext(c)
	if userID == 0 {
		return c.JSON(http.StatusUnauthorized, models.ErrorResponse(401, "Unauthorized"))
	}

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "Invalid order ID"))
	}

	// 先检查订单是否属于当前用户
	var orderReply models.OrderResponse
	if err := h.orderService.GetOrder(c.Request().Context(), &id, &orderReply); err != nil {
		return c.JSON(http.StatusNotFound, models.ErrorResponse(404, err.Error()))
	}

	if orderReply.UserID != userID {
		return c.JSON(http.StatusForbidden, models.ErrorResponse(403, "Access denied"))
	}

	var result bool
	if err := h.orderService.CancelOrder(c.Request().Context(), &id, &result); err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, err.Error()))
	}

	return c.JSON(http.StatusOK, models.SuccessResponse(map[string]bool{
		"success": result,
	}))
}

// UpdateOrderStatus 更新订单状态 (管理员接口)
func (h *OrderHandler) UpdateOrderStatus(c echo.Context) error {
	var req models.OrderStatusUpdateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "Invalid request"))
	}

	if req.OrderID == 0 || req.Status == 0 {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "Invalid parameters"))
	}

	var result bool
	if err := h.orderService.UpdateOrderStatus(c.Request().Context(), &req, &result); err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, err.Error()))
	}

	return c.JSON(http.StatusOK, models.SuccessResponse(map[string]bool{
		"success": result,
	}))
}

// JWTMiddleware JWT中间件
func (h *OrderHandler) JWTMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		authHeader := c.Request().Header.Get("Authorization")
		if authHeader == "" {
			return c.JSON(http.StatusUnauthorized, models.ErrorResponse(401, "Authorization header required"))
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			return c.JSON(http.StatusUnauthorized, models.ErrorResponse(401, "Invalid authorization header format"))
		}

		claims, err := h.jwt.ParseToken(tokenString)
		if err != nil {
			return c.JSON(http.StatusUnauthorized, models.ErrorResponse(401, "Invalid token"))
		}

		// 将用户信息存入上下文
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)

		return next(c)
	}
}

// getUserIDFromContext 从上下文获取用户ID
func (h *OrderHandler) getUserIDFromContext(c echo.Context) int64 {
	userID := c.Get("user_id")
	if userID == nil {
		return 0
	}
	if id, ok := userID.(int64); ok {
		return id
	}
	return 0
}
