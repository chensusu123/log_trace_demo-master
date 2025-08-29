package models

import (
	"time"
)

// Product 商品模型
type Product struct {
	ID          int64     `json:"id" xorm:"'id' pk autoincr"`
	Name        string    `json:"name" xorm:"'name' varchar(255) notnull"`
	Description string    `json:"description" xorm:"'description' text"`
	Price       float64   `json:"price" xorm:"'price' decimal(10,2) notnull"`
	Stock       int       `json:"stock" xorm:"'stock' int default(0)"`
	Sales       int       `json:"sales" xorm:"'sales' int default(0)"` // 销量
	CategoryID  int64     `json:"category_id" xorm:"'category_id' bigint"`
	ImageURL    string    `json:"image_url" xorm:"'image_url' varchar(500)"`
	Status      int       `json:"status" xorm:"'status' tinyint default(1)"` // 1:上架 0:下架
	CreatedAt   time.Time `json:"created_at" xorm:"'created_at' created"`
	UpdatedAt   time.Time `json:"updated_at" xorm:"'updated_at' updated"`
}

// TableName 表名
func (Product) TableName() string {
	return "products"
}

// Category 商品分类模型
type Category struct {
	ID        int64     `json:"id" xorm:"'id' pk autoincr"`
	Name      string    `json:"name" xorm:"'name' varchar(100) notnull"`
	ParentID  int64     `json:"parent_id" xorm:"'parent_id' bigint default(0)"`
	Sort      int       `json:"sort" xorm:"'sort' int default(0)"`
	Status    int       `json:"status" xorm:"'status' tinyint default(1)"`
	CreatedAt time.Time `json:"created_at" xorm:"'created_at' created"`
	UpdatedAt time.Time `json:"updated_at" xorm:"'updated_at' updated"`
}

// TableName 表名
func (Category) TableName() string {
	return "categories"
}

// ProductCreateRequest 创建商品请求
type ProductCreateRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Stock       int     `json:"stock"`
	CategoryID  int64   `json:"category_id"`
	ImageURL    string  `json:"image_url"`
}

// ProductUpdateRequest 更新商品请求
type ProductUpdateRequest struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Stock       int     `json:"stock"`
	CategoryID  int64   `json:"category_id"`
	ImageURL    string  `json:"image_url"`
	Status      int     `json:"status"`
}

// StockUpdateRequest 库存更新请求
type StockUpdateRequest struct {
	ProductID int64  `json:"product_id"`
	Quantity  int    `json:"quantity"`
	Type      string `json:"type"` // add, subtract
}

// ProductListRequest 商品列表请求
type ProductListRequest struct {
	Page       int    `json:"page"`
	PageSize   int    `json:"page_size"`
	CategoryID int64  `json:"category_id"`
	Keyword    string `json:"keyword"`
	Status     int    `json:"status"`
}
