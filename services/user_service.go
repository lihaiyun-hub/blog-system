package services

import (
	"errors"
	"fmt"
	"time"

	"blog.io/config"
	"blog.io/dto/user"
	"blog.io/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// 用户注册
func Register(user *models.User, db *gorm.DB) (err error) {
	// 1. 检查当前用户是否已经注册
	var existingUser models.User
	result := db.Where("username = ? OR email = ?", user.Username, user.Email).First(&existingUser)

	if result.Error == nil {
		// 用户已存在
		if existingUser.Username == user.Username {
			return fmt.Errorf("用户名 %s 已被注册", user.Username)
		}
		if existingUser.Email == user.Email {
			return fmt.Errorf("邮箱 %s 已被注册", user.Email)
		}
	} else if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		// 其他数据库错误
		return fmt.Errorf("检查用户是否存在时出错: %w", result.Error)
	}

	// 2. 对用户的密码进行加密
	hashedPassword, err := hashPassword(user.Password)
	if err != nil {
		return fmt.Errorf("密码加密失败: %w", err)
	}
	user.Password = hashedPassword

	// 3. 保存数据
	if err := db.Create(user).Error; err != nil {
		return fmt.Errorf("用户注册失败: %w", err)
	}

	return nil

}

// 密码加密函数
func hashPassword(password string) (string, error) {
	// 使用 bcrypt 加密密码
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedBytes), nil
}

// 用户登陆
func Login(user *dto.LoginRequest, db *gorm.DB) (string, models.User, error) {
	// 1. 校验当前用户是否已经注册
	var existingUser models.User
	err := db.Where("username = ? OR email = ?", user.Username, user.Username).First(&existingUser).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", models.User{}, fmt.Errorf("用户不存在")
	} else if err != nil {
		return "", models.User{}, fmt.Errorf("查询用户失败: %w", err)
	}

	// 2. 校验当前用户密码是否正确
	if err := verifyPassword(existingUser.Password, user.Password); err != nil {
		return "", models.User{}, fmt.Errorf("密码错误")
	}

	// 3. 返回JWT
	token, err := config.GenerateToken(existingUser.ID, existingUser.Username, existingUser.Email)
	if err != nil {
		return "", models.User{}, fmt.Errorf("生成Token失败: %w", err)
	}

	return token, existingUser, nil

}

// 验证密码
func verifyPassword(hashedPassword, plainPassword string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword))
}

// UpdateProfileRequest 更新用户信息请求结构体（在 services 层定义以避免循环依赖）
type UpdateProfileRequest struct {
	FirstName *string `json:"first_name"`
	LastName  *string `json:"last_name"`
	Avatar    *string `json:"avatar"`
	Bio       *string `json:"bio"`
}

// UpdateUserProfile 更新用户个人信息
func UpdateUserProfile(userID uint, req *UpdateProfileRequest, db *gorm.DB) error {
	var user models.User
	if err := db.First(&user, userID).Error; err != nil {
		return fmt.Errorf("用户不存在: %w", err)
	}

	updates := make(map[string]interface{})
	if req.FirstName != nil {
		updates["first_name"] = *req.FirstName
	}
	if req.LastName != nil {
		updates["last_name"] = *req.LastName
	}
	if req.Avatar != nil {
		updates["avatar"] = *req.Avatar
	}
	if req.Bio != nil {
		updates["bio"] = *req.Bio
	}

	if len(updates) == 0 {
		return nil // nothing to update
	}

	updates["updated_at"] = time.Now()

	result := db.Model(&models.User{}).Where("id = ?", userID).Updates(updates)
	if result.Error != nil {
		return fmt.Errorf("更新用户信息失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("用户信息未更新")
	}

	return nil
}
