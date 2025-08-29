package models

import (
	"time"
)

// User 用户模型
type User struct {
	ID        int64     `json:"id" xorm:"'id' pk autoincr"`
	Username  string    `json:"username" xorm:"'username' varchar(50) notnull unique"`
	Email     string    `json:"email" xorm:"'email' varchar(100) notnull unique"`
	Password  string    `json:"-" xorm:"'password' varchar(255) notnull"`
	Phone     string    `json:"phone" xorm:"'phone' varchar(20)"`
	Balance   float64   `json:"balance" xorm:"'balance' decimal(10,2) default(0)"`
	Status    int       `json:"status" xorm:"'status' tinyint default(1)"` // 1:正常 0:禁用
	CreatedAt time.Time `json:"created_at" xorm:"'created_at' created"`
	UpdatedAt time.Time `json:"updated_at" xorm:"'updated_at' updated"`
}

// TableName 表名
func (User) TableName() string {
	return "users"
}

// UserResponse 用户响应结构
type UserResponse struct {
	ID       int64   `json:"id"`
	Username string  `json:"username"`
	Email    string  `json:"email"`
	Phone    string  `json:"phone"`
	Balance  float64 `json:"balance"`
	Status   int     `json:"status"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// RegisterRequest 注册请求
type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Phone    string `json:"phone"`
}

// BalanceUpdateRequest 余额更新请求
type BalanceUpdateRequest struct {
	UserID int64   `json:"user_id"`
	Amount float64 `json:"amount"`
	Type   string  `json:"type"` // add, subtract
}
