package models

// Response 通用响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// PageResponse 分页响应结构
type PageResponse struct {
	List     interface{} `json:"list"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

// SuccessResponse 成功响应
func SuccessResponse(data interface{}) Response {
	return Response{
		Code:    200,
		Message: "success",
		Data:    data,
	}
}

// ErrorResponse 错误响应
func ErrorResponse(code int, message string) Response {
	return Response{
		Code:    code,
		Message: message,
	}
}

// MessageQueueEvent 消息队列事件
type MessageQueueEvent struct {
	Type      string      `json:"type"`
	Data      interface{} `json:"data"`
	Timestamp int64       `json:"timestamp"`
}

// InventoryDeductEvent 库存扣减事件
type InventoryDeductEvent struct {
	OrderID int64                 `json:"order_id"`
	UserID  int64                 `json:"user_id"`
	Items   []InventoryDeductItem `json:"items"`
	Amount  float64               `json:"amount"`
}

// InventoryDeductItem 库存扣减商品项
type InventoryDeductItem struct {
	ProductID int64 `json:"product_id"`
	Quantity  int   `json:"quantity"`
}

// BalanceDeductEvent 余额扣减事件
type BalanceDeductEvent struct {
	OrderID int64   `json:"order_id"`
	UserID  int64   `json:"user_id"`
	Amount  float64 `json:"amount"`
}
