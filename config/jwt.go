package config

import (
	"time"

	"github.com/golang-jwt/jwt/v4"
)

type JWTConfig struct {
	SecretKey     string
	ExpireHours   int
	Issuer        string
}

var JWT = JWTConfig{
	SecretKey:   "asdfasdasds", // 生产环境请修改为强密钥
	ExpireHours: 24, // token 有效期24小时
	Issuer:      "blog.io",
}

// 自定义 Claims 结构（移除 Role 字段）
type CustomClaims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	jwt.RegisteredClaims
}

// 生成 Token（移除 role 参数）
func GenerateToken(userID uint, username, email string) (string, error) {
	claims := CustomClaims{
		UserID:   userID,
		Username: username,
		Email:    email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(JWT.ExpireHours) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    JWT.Issuer,
			Subject:   username,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(JWT.SecretKey))
}

// 解析 Token（保持不变）
func ParseToken(tokenString string) (*CustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(JWT.SecretKey), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, jwt.ErrSignatureInvalid
}