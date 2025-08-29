package handler

import (
	"net/http"
	"strconv"
	"strings"

	"log_trace_demo/common/models"
	"log_trace_demo/common/utils"
	"log_trace_demo/user-service/service"

	"github.com/labstack/echo/v4"
)

// UserHandler 用户处理器
type UserHandler struct {
	userService *service.UserService
	jwt         *utils.JWTUtil
}

// NewUserHandler 创建用户处理器
func NewUserHandler(userService *service.UserService, jwt *utils.JWTUtil) *UserHandler {
	return &UserHandler{
		userService: userService,
		jwt:         jwt,
	}
}

// Register 用户注册
func (h *UserHandler) Register(c echo.Context) error {
	var req models.RegisterRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "Invalid request"))
	}

	// 基本验证
	if req.Username == "" || req.Email == "" || req.Password == "" {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "Username, email and password are required"))
	}

	var reply models.UserResponse
	if err := h.userService.Register(c.Request().Context(), &req, &reply); err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, err.Error()))
	}

	return c.JSON(http.StatusOK, models.SuccessResponse(reply))
}

// Login 用户登录
func (h *UserHandler) Login(c echo.Context) error {
	var req models.LoginRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "Invalid request"))
	}

	if req.Username == "" || req.Password == "" {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "Username and password are required"))
	}

	var token string
	if err := h.userService.Login(c.Request().Context(), &req, &token); err != nil {
		return c.JSON(http.StatusUnauthorized, models.ErrorResponse(401, err.Error()))
	}

	return c.JSON(http.StatusOK, models.SuccessResponse(map[string]string{
		"token": token,
	}))
}

// GetProfile 获取用户信息
func (h *UserHandler) GetProfile(c echo.Context) error {
	userID := h.getUserIDFromContext(c)
	if userID == 0 {
		return c.JSON(http.StatusUnauthorized, models.ErrorResponse(401, "Unauthorized"))
	}

	var reply models.UserResponse
	if err := h.userService.GetUserInfo(c.Request().Context(), &userID, &reply); err != nil {
		return c.JSON(http.StatusNotFound, models.ErrorResponse(404, err.Error()))
	}

	return c.JSON(http.StatusOK, models.SuccessResponse(reply))
}

// GetBalance 获取用户余额
func (h *UserHandler) GetBalance(c echo.Context) error {
	userID := h.getUserIDFromContext(c)
	if userID == 0 {
		return c.JSON(http.StatusUnauthorized, models.ErrorResponse(401, "Unauthorized"))
	}

	var balance float64
	if err := h.userService.GetBalance(c.Request().Context(), &userID, &balance); err != nil {
		return c.JSON(http.StatusNotFound, models.ErrorResponse(404, err.Error()))
	}

	return c.JSON(http.StatusOK, models.SuccessResponse(map[string]float64{
		"balance": balance,
	}))
}

// UpdateBalance 更新用户余额 (管理员接口)
func (h *UserHandler) UpdateBalance(c echo.Context) error {
	var req models.BalanceUpdateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "Invalid request"))
	}

	if req.UserID == 0 || req.Amount <= 0 || (req.Type != "add" && req.Type != "subtract") {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "Invalid parameters"))
	}

	var result bool
	if err := h.userService.UpdateBalance(c.Request().Context(), &req, &result); err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, err.Error()))
	}

	return c.JSON(http.StatusOK, models.SuccessResponse(map[string]bool{
		"success": result,
	}))
}

// GetUserByID 根据用户ID获取用户信息 (管理员接口)
func (h *UserHandler) GetUserByID(c echo.Context) error {
	userIDStr := c.Param("id")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "Invalid user ID"))
	}

	var reply models.UserResponse
	if err := h.userService.GetUserInfo(c.Request().Context(), &userID, &reply); err != nil {
		return c.JSON(http.StatusNotFound, models.ErrorResponse(404, err.Error()))
	}

	return c.JSON(http.StatusOK, models.SuccessResponse(reply))
}

// JWTMiddleware JWT中间件
func (h *UserHandler) JWTMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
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
func (h *UserHandler) getUserIDFromContext(c echo.Context) int64 {
	userID := c.Get("user_id")
	if userID == nil {
		return 0
	}
	if id, ok := userID.(int64); ok {
		return id
	}
	return 0
}
