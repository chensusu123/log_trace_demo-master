package models

import (
	"time"
)

// Order 订单模型
type Order struct {
	ID          int64     `json:"id" xorm:"'id' pk autoincr"`
	OrderNo     string    `json:"order_no" xorm:"'order_no' varchar(50) notnull unique"`
	UserID      int64     `json:"user_id" xorm:"'user_id' bigint notnull"`
	TotalAmount float64   `json:"total_amount" xorm:"'total_amount' decimal(10,2) notnull"`
	Status      int       `json:"status" xorm:"'status' tinyint default(1)"` // 1:待支付 2:已支付 3:已取消 4:已完成
	PaymentType string    `json:"payment_type" xorm:"'payment_type' varchar(20)"`
	Address     string    `json:"address" xorm:"'address' text"`
	Phone       string    `json:"phone" xorm:"'phone' varchar(20)"`
	Remark      string    `json:"remark" xorm:"'remark' text"`
	CreatedAt   time.Time `json:"created_at" xorm:"'created_at' created"`
	UpdatedAt   time.Time `json:"updated_at" xorm:"'updated_at' updated"`
}

// TableName 表名
func (Order) TableName() string {
	return "orders"
}

// OrderItem 订单明细模型
type OrderItem struct {
	ID        int64     `json:"id" xorm:"'id' pk autoincr"`
	OrderID   int64     `json:"order_id" xorm:"'order_id' bigint notnull"`
	ProductID int64     `json:"product_id" xorm:"'product_id' bigint notnull"`
	Quantity  int       `json:"quantity" xorm:"'quantity' int notnull"`
	Price     float64   `json:"price" xorm:"'price' decimal(10,2) notnull"`
	Amount    float64   `json:"amount" xorm:"'amount' decimal(10,2) notnull"`
	CreatedAt time.Time `json:"created_at" xorm:"'created_at' created"`
}

// TableName 表名
func (OrderItem) TableName() string {
	return "order_items"
}

// OrderCreateRequest 创建订单请求
type OrderCreateRequest struct {
	UserID      int64             `json:"user_id"`
	Items       []OrderItemCreate `json:"items"`
	Address     string            `json:"address"`
	Phone       string            `json:"phone"`
	PaymentType string            `json:"payment_type"`
	Remark      string            `json:"remark"`
}

// OrderItemCreate 订单明细创建
type OrderItemCreate struct {
	ProductID int64 `json:"product_id"`
	Quantity  int   `json:"quantity"`
}

// OrderResponse 订单响应
type OrderResponse struct {
	Order
	Items []OrderItemResponse `json:"items"`
}

// OrderItemResponse 订单明细响应
type OrderItemResponse struct {
	OrderItem
	ProductName string `json:"product_name"`
}

// OrderListRequest 订单列表请求
type OrderListRequest struct {
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
	UserID   int64 `json:"user_id"`
	Status   int   `json:"status"`
}

// OrderStatusUpdateRequest 订单状态更新请求
type OrderStatusUpdateRequest struct {
	OrderID int64 `json:"order_id"`
	Status  int   `json:"status"`
}

// OrderListResponse 订单列表响应（包含用户名和商品明细）
type OrderListResponse struct {
	Order
	Username string              `json:"username"` // 用户名
	Items    []OrderItemResponse `json:"items"`    // 订单明细
}

// OrderListPageResponse 订单列表分页响应
type OrderListPageResponse struct {
	List     []OrderListResponse `json:"list"`
	Total    int64               `json:"total"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"page_size"`
}
