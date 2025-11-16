package util

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"blog.io/models"
	"github.com/golang-jwt/jwt/v4"
)

// JWT配置
type JWTConfig struct {
	SecretKey   string
	ExpireHours int
	Issuer      string
}

var jwtConfig = JWTConfig{
	SecretKey:   "your-secret-key-change-in-production",
	ExpireHours: 24,
	Issuer:      "your-app-name",
}

// 自定义声明结构
type CustomClaims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	jwt.RegisteredClaims
}

// 生成JWT（使用自定义声明）
func GenerateJWT(user models.User) (string, error) {
	claims := CustomClaims{
		UserID:   user.ID,
		Username: user.Username,
		Email:    user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * time.Duration(jwtConfig.ExpireHours))),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    jwtConfig.Issuer,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(jwtConfig.SecretKey))
}

// ExtractTokenFromHeader 从Authorization头中提取token
func ExtractTokenFromHeader(authHeader string) (string, error) {
	if authHeader == "" {
		return "", errors.New("authorization header is required")
	}

	// 检查Bearer前缀
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return "", errors.New("authorization header format must be Bearer {token}")
	}

	// 提取token（移除"Bearer "前缀）
	token := strings.TrimSpace(authHeader[7:])
	if token == "" {
		return "", errors.New("token cannot be empty")
	}

	return token, nil
}

// VerifyJWT 验证JWT令牌并返回解析后的声明
func VerifyJWT(tokenString string) (*CustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(jwtConfig.SecretKey), nil
	})

	if err != nil {
		return nil, fmt.Errorf("token parsing failed: %w", err)
	}

	if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}

// VerifyJWTFromHeader 从Authorization头验证JWT（推荐使用）
func VerifyJWTFromHeader(authHeader string) (*CustomClaims, error) {
	tokenString, err := ExtractTokenFromHeader(authHeader)
	if err != nil {
		return nil, err
	}
	return VerifyJWT(tokenString)
}

// 便捷函数
func GetUserIDFromHeader(authHeader string) (uint, error) {
	claims, err := VerifyJWTFromHeader(authHeader)
	if err != nil {
		return 0, err
	}
	return claims.UserID, nil
}

func GetUsernameFromHeader(authHeader string) (string, error) {
	claims, err := VerifyJWTFromHeader(authHeader)
	if err != nil {
		return "", err
	}
	return claims.Username, nil
}
