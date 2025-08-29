package utils

import (
	"errors"
	"time"

	"github.com/dgrijalva/jwt-go"
)

// Claims JWT声明
type Claims struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	jwt.StandardClaims
}

// JWTUtil JWT工具
type JWTUtil struct {
	secretKey  []byte
	expireTime int
}

// NewJWTUtil 创建JWT工具
func NewJWTUtil(secretKey string, expireTime int) *JWTUtil {
	return &JWTUtil{
		secretKey:  []byte(secretKey),
		expireTime: expireTime,
	}
}

// GenerateToken 生成Token
func (j *JWTUtil) GenerateToken(userID int64, username string) (string, error) {
	claims := Claims{
		UserID:   userID,
		Username: username,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().Add(time.Duration(j.expireTime) * time.Second).Unix(),
			IssuedAt:  time.Now().Unix(),
			Issuer:    "ecommerce",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(j.secretKey)
}

// ParseToken 解析Token
func (j *JWTUtil) ParseToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return j.secretKey, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}

// RefreshToken 刷新Token
func (j *JWTUtil) RefreshToken(tokenString string) (string, error) {
	claims, err := j.ParseToken(tokenString)
	if err != nil {
		return "", err
	}

	// 检查是否在刷新时间窗口内（过期前30分钟可刷新）
	refreshWindow := int64(1800) // 30分钟
	if time.Now().Unix() > claims.ExpiresAt-refreshWindow {
		return j.GenerateToken(claims.UserID, claims.Username)
	}

	return tokenString, nil
}
