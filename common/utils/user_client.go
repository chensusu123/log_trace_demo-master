package utils

import (
	"context"
	"encoding/json"
	"fmt"

	"log_trace_demo/common/models"
)

// UserServiceClient 用户服务HTTP客户端
type UserServiceClient struct {
	httpClient *HTTPClient
}

// NewUserServiceClient 创建用户服务客户端
func NewUserServiceClient(baseURL string) *UserServiceClient {
	return &UserServiceClient{
		httpClient: NewHTTPClient(baseURL),
	}
}

// UpdateBalance 更新用户余额
func (c *UserServiceClient) UpdateBalance(ctx context.Context, req *models.BalanceUpdateRequest) (bool, error) {
	var response models.Response
	err := c.httpClient.PutJSON(ctx, "/api/v1/admin/users/balance", req, &response, nil)
	if err != nil {
		return false, fmt.Errorf("update balance request failed: %v", err)
	}

	if response.Code != 200 {
		return false, fmt.Errorf("update balance failed: %s", response.Message)
	}

	// 检查响应数据
	if data, ok := response.Data.(map[string]interface{}); ok {
		if success, exists := data["success"]; exists {
			if successBool, ok := success.(bool); ok {
				return successBool, nil
			}
		}
	}

	return false, fmt.Errorf("invalid response format")
}

// GetUserInfo 获取用户信息
func (c *UserServiceClient) GetUserInfo(ctx context.Context, userID int64, token string) (*models.UserResponse, error) {
	headers := map[string]string{
		"Authorization": "Bearer " + token,
	}

	var response models.Response
	err := c.httpClient.GetJSON(ctx, "/api/v1/users/profile", &response, headers)
	if err != nil {
		return nil, fmt.Errorf("get user info request failed: %v", err)
	}

	if response.Code != 200 {
		return nil, fmt.Errorf("get user info failed: %s", response.Message)
	}

	// 解析用户信息
	if response.Data != nil {
		userBytes, err := json.Marshal(response.Data)
		if err != nil {
			return nil, fmt.Errorf("marshal user data failed: %v", err)
		}

		var userInfo models.UserResponse
		if err := json.Unmarshal(userBytes, &userInfo); err != nil {
			return nil, fmt.Errorf("unmarshal user data failed: %v", err)
		}

		return &userInfo, nil
	}

	return nil, fmt.Errorf("no user data in response")
}

// GetBalance 获取用户余额
func (c *UserServiceClient) GetBalance(ctx context.Context, token string) (float64, error) {
	headers := map[string]string{
		"Authorization": "Bearer " + token,
	}

	var response models.Response
	err := c.httpClient.GetJSON(ctx, "/api/v1/users/balance", &response, headers)
	if err != nil {
		return 0, fmt.Errorf("get balance request failed: %v", err)
	}

	if response.Code != 200 {
		return 0, fmt.Errorf("get balance failed: %s", response.Message)
	}

	// 检查响应数据
	if data, ok := response.Data.(map[string]interface{}); ok {
		if balance, exists := data["balance"]; exists {
			if balanceFloat, ok := balance.(float64); ok {
				return balanceFloat, nil
			}
		}
	}

	return 0, fmt.Errorf("invalid response format")
}

// CheckUserExists 检查用户是否存在（简单实现，通过获取用户信息来判断）
func (c *UserServiceClient) CheckUserExists(ctx context.Context, userID int64, token string) (bool, error) {
	_, err := c.GetUserInfo(ctx, userID, token)
	if err != nil {
		// 如果是认证错误或用户不存在，返回false
		return false, nil
	}
	return true, nil
}

// GetUserInfoByID 根据用户ID获取用户信息（用于内部服务调用）
func (c *UserServiceClient) GetUserInfoByID(ctx context.Context, userID int64) (*models.UserResponse, error) {
	var response models.Response
	path := fmt.Sprintf("/api/v1/admin/users/%d", userID)
	err := c.httpClient.GetJSON(ctx, path, &response, nil)
	if err != nil {
		return nil, fmt.Errorf("get user info by ID request failed: %v", err)
	}

	if response.Code != 200 {
		return nil, fmt.Errorf("get user info by ID failed: %s", response.Message)
	}

	// 解析用户信息
	if response.Data != nil {
		userBytes, err := json.Marshal(response.Data)
		if err != nil {
			return nil, fmt.Errorf("marshal user data failed: %v", err)
		}

		var userInfo models.UserResponse
		if err := json.Unmarshal(userBytes, &userInfo); err != nil {
			return nil, fmt.Errorf("unmarshal user data failed: %v", err)
		}

		return &userInfo, nil
	}

	return nil, fmt.Errorf("no user data in response")
}
