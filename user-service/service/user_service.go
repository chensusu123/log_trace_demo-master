package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"log_trace_demo/common/models"
	"log_trace_demo/common/utils"

	"github.com/go-xorm/xorm"
)

// UserService 用户服务
type UserService struct {
	db  *xorm.Engine
	jwt *utils.JWTUtil
}

// NewUserService 创建用户服务
func NewUserService(db *xorm.Engine, jwt *utils.JWTUtil) *UserService {
	return &UserService{
		db:  db,
		jwt: jwt,
	}
}

// Register 用户注册
func (s *UserService) Register(ctx context.Context, req *models.RegisterRequest, reply *models.UserResponse) error {
	// 检查用户名是否已存在
	exists, err := s.db.Where(fmt.Sprintf("username = '%s'", req.Username)).Exist(&models.User{})
	if err != nil {
		return fmt.Errorf("check username exists failed: %v", err)
	}
	if exists {
		return errors.New("username already exists")
	}

	// 检查邮箱是否已存在
	exists, err = s.db.Where(fmt.Sprintf("email = '%s'", req.Email)).Exist(&models.User{})
	if err != nil {
		return fmt.Errorf("check email exists failed: %v", err)
	}
	if exists {
		return errors.New("email already exists")
	}

	// 加密密码
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return fmt.Errorf("hash password failed: %v", err)
	}

	// 创建用户
	user := &models.User{
		Username: req.Username,
		Email:    req.Email,
		Password: hashedPassword,
		Phone:    req.Phone,
		Balance:  0,
		Status:   1,
	}

	_, err = s.db.Insert(user)
	if err != nil {
		return fmt.Errorf("create user failed: %v", err)
	}

	*reply = models.UserResponse{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
		Phone:    user.Phone,
		Balance:  user.Balance,
		Status:   user.Status,
	}

	log.Printf("User registered successfully: %s", user.Username)
	return nil
}

// Login 用户登录
func (s *UserService) Login(ctx context.Context, req *models.LoginRequest, reply *string) error {
	user := &models.User{}
	has, err := s.db.Where(fmt.Sprintf("username = '%s'", req.Username)).Get(user)
	if err != nil {
		return fmt.Errorf("get user failed: %v", err)
	}
	if !has {
		return errors.New("user not found")
	}

	// 验证密码
	if !utils.CheckPassword(user.Password, req.Password) {
		return errors.New("invalid password")
	}

	// 检查用户状态
	if user.Status != 1 {
		return errors.New("user is disabled")
	}

	// 生成JWT token
	token, err := s.jwt.GenerateToken(user.ID, user.Username)
	if err != nil {
		return fmt.Errorf("generate token failed: %v", err)
	}

	*reply = token
	log.Printf("User login successfully: %s", user.Username)
	return nil
}

// GetUserInfo 获取用户信息
func (s *UserService) GetUserInfo(ctx context.Context, userID *int64, reply *models.UserResponse) error {
	user := &models.User{}
	has, err := s.db.ID(*userID).Get(user)
	if err != nil {
		return fmt.Errorf("get user failed: %v", err)
	}
	if !has {
		return errors.New("user not found")
	}

	*reply = models.UserResponse{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
		Phone:    user.Phone,
		Balance:  user.Balance,
		Status:   user.Status,
	}

	return nil
}

// UpdateBalance 更新用户余额
func (s *UserService) UpdateBalance(ctx context.Context, req *models.BalanceUpdateRequest, reply *bool) error {
	sess := s.db.NewSession()
	defer sess.Close()

	if err := sess.Begin(); err != nil {
		return fmt.Errorf("begin transaction failed: %v", err)
	}

	user := &models.User{}
	has, err := sess.ID(req.UserID).Get(user)
	if err != nil {
		sess.Rollback()
		return fmt.Errorf("get user failed: %v", err)
	}
	if !has {
		sess.Rollback()
		return errors.New("user not found")
	}

	time.Sleep(50 * time.Millisecond)

	var newBalance float64
	switch req.Type {
	case "add":
		newBalance = user.Balance + req.Amount
	case "subtract":
		if user.Balance < req.Amount {
			sess.Rollback()
			return errors.New("insufficient balance")
		}
		newBalance = user.Balance - req.Amount
	default:
		sess.Rollback()
		return errors.New("invalid update type")
	}

	_, err = sess.ID(req.UserID).Update(&models.User{Balance: newBalance})
	if err != nil {
		sess.Rollback()
		return fmt.Errorf("update balance failed: %v", err)
	}

	if err := sess.Commit(); err != nil {
		return fmt.Errorf("commit transaction failed: %v", err)
	}

	*reply = true
	log.Printf("User balance updated: userID=%d, type=%s, amount=%.2f, newBalance=%.2f",
		req.UserID, req.Type, req.Amount, newBalance)
	return nil
}

// GetBalance 获取用户余额
func (s *UserService) GetBalance(ctx context.Context, userID *int64, reply *float64) error {
	user := &models.User{}
	has, err := s.db.ID(*userID).Cols("balance").Get(user)
	if err != nil {
		return fmt.Errorf("get user balance failed: %v", err)
	}
	if !has {
		return errors.New("user not found")
	}

	*reply = user.Balance
	return nil
}
