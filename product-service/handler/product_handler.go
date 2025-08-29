package handler

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"log_trace_demo/common/models"
	"log_trace_demo/product-service/service"
)

// ProductHandler 商品处理器
type ProductHandler struct {
	productService *service.ProductService
}

// NewProductHandler 创建商品处理器
func NewProductHandler(productService *service.ProductService) *ProductHandler {
	return &ProductHandler{
		productService: productService,
	}
}

// CreateProduct 创建商品
func (h *ProductHandler) CreateProduct(c echo.Context) error {
	var req models.ProductCreateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "Invalid request"))
	}

	if req.Name == "" || req.Price <= 0 {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "Name and price are required"))
	}

	var reply models.Product
	if err := h.productService.CreateProduct(c.Request().Context(), &req, &reply); err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, err.Error()))
	}

	return c.JSON(http.StatusOK, models.SuccessResponse(reply))
}

// UpdateProduct 更新商品
func (h *ProductHandler) UpdateProduct(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "Invalid product ID"))
	}

	var req models.ProductUpdateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "Invalid request"))
	}

	req.ID = id

	var result bool
	if err := h.productService.UpdateProduct(c.Request().Context(), &req, &result); err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, err.Error()))
	}

	return c.JSON(http.StatusOK, models.SuccessResponse(map[string]bool{
		"success": result,
	}))
}

// GetProduct 获取商品详情
func (h *ProductHandler) GetProduct(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "Invalid product ID"))
	}

	var reply models.Product
	if err := h.productService.GetProduct(c.Request().Context(), &id, &reply); err != nil {
		return c.JSON(http.StatusNotFound, models.ErrorResponse(404, err.Error()))
	}

	return c.JSON(http.StatusOK, models.SuccessResponse(reply))
}

// GetProductList 获取商品列表
func (h *ProductHandler) GetProductList(c echo.Context) error {
	var req models.ProductListRequest

	// 解析查询参数
	page, _ := strconv.Atoi(c.QueryParam("page"))
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))
	categoryID, _ := strconv.ParseInt(c.QueryParam("category_id"), 10, 64)
	status, _ := strconv.Atoi(c.QueryParam("status"))

	req.Page = page
	req.PageSize = pageSize
	req.CategoryID = categoryID
	req.Keyword = c.QueryParam("keyword")
	req.Status = status

	var reply models.PageResponse
	if err := h.productService.GetProductList(c.Request().Context(), &req, &reply); err != nil {
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse(500, err.Error()))
	}

	return c.JSON(http.StatusOK, models.SuccessResponse(reply))
}

// UpdateStock 更新库存
func (h *ProductHandler) UpdateStock(c echo.Context) error {
	var req models.StockUpdateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "Invalid request"))
	}

	if req.ProductID == 0 || req.Quantity <= 0 || (req.Type != "add" && req.Type != "subtract") {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "Invalid parameters"))
	}

	var result bool
	if err := h.productService.UpdateStock(c.Request().Context(), &req, &result); err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, err.Error()))
	}

	return c.JSON(http.StatusOK, models.SuccessResponse(map[string]bool{
		"success": result,
	}))
}

// GetStock 获取商品库存
func (h *ProductHandler) GetStock(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "Invalid product ID"))
	}

	var stock int
	if err := h.productService.GetStock(c.Request().Context(), &id, &stock); err != nil {
		return c.JSON(http.StatusNotFound, models.ErrorResponse(404, err.Error()))
	}

	return c.JSON(http.StatusOK, models.SuccessResponse(map[string]int{
		"stock": stock,
	}))
}

// CheckStock 检查库存
func (h *ProductHandler) CheckStock(c echo.Context) error {
	var req models.StockUpdateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "Invalid request"))
	}

	if req.ProductID == 0 || req.Quantity <= 0 {
		return c.JSON(http.StatusBadRequest, models.ErrorResponse(400, "Invalid parameters"))
	}

	var available bool
	if err := h.productService.CheckStock(c.Request().Context(), &req, &available); err != nil {
		return c.JSON(http.StatusNotFound, models.ErrorResponse(404, err.Error()))
	}

	return c.JSON(http.StatusOK, models.SuccessResponse(map[string]bool{
		"available": available,
	}))
}
