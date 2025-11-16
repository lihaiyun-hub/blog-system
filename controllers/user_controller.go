package controllers

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"blog.io/models"
	"blog.io/services"
	"blog.io/dto/user"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// UserController 用户控制器
type UserController struct {
	db *gorm.DB
}



// NewUserController 创建用户控制器实例
func NewUserController(db *gorm.DB) *UserController {
	return &UserController{db: db}
}

// Register 用户注册接口
// @Summary 用户注册
// @Description 用户注册接口
// @Tags 用户
// @Accept json
// @Produce json
// @Param request body RegisterRequest true "注册信息"
// @Success 201 {object} gin.H "注册成功"
// @Failure 400 {object} gin.H "请求参数错误"
// @Failure 500 {object} gin.H "服务器错误"
// @Router /api/register [post]
func (uc *UserController) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "请求参数错误",
			"details": err.Error(),
		})
		return
	}

	// 创建用户对象
	user := &models.User{
		Username:  req.Username,
		Email:     req.Email,
		Password:  req.Password,
		FirstName: req.FirstName,
		LastName:  req.LastName,
	}

	// 调用注册函数
	if err := services.Register(user, uc.db); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// 构建响应数据（不返回密码等敏感信息）
	userResponse := dto.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Avatar:    user.Avatar,
		Bio:       user.Bio,
		PostCount: user.PostCount,
		CreatedAt: user.CreatedAt,
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "注册成功",
		"user":    userResponse,
	})
}

// Login 用户登录接口
// @Summary 用户登录
// @Description 用户登录接口
// @Tags 用户
// @Accept json
// @Produce json
// @Param request body LoginRequest true "登录信息"
// @Success 200 {object} gin.H "登录成功"
// @Failure 400 {object} gin.H "请求参数错误"
// @Failure 401 {object} gin.H "用户名或密码错误"
// @Failure 500 {object} gin.H "服务器错误"
// @Router /api/login [post]
func (uc *UserController) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "请求参数错误",
			"details": err.Error(),
		})
		return
	}

	

	token, u, err := services.Login(&req, uc.db)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}

	// 构建用户响应数据
	userResponse := dto.UserResponse{
		ID:        u.ID,
		Username:  u.Username,
		Email:     u.Email,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Avatar:    u.Avatar,
		Bio:       u.Bio,
		PostCount: u.PostCount,
		CreatedAt: u.CreatedAt,
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "登录成功",
		"token":   token,
		"user":    userResponse,
	})
}

// GetProfile 获取用户个人信息
// @Summary 获取用户个人信息
// @Description 获取当前登录用户的个人信息
// @Tags 用户
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} gin.H "获取成功"
// @Failure 401 {object} gin.H "未授权"
// @Failure 500 {object} gin.H "服务器错误"
// @Router /api/profile [get]
func (uc *UserController) GetProfile(c *gin.Context) {
	// 从JWT中获取用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "未授权访问",
		})
		return
	}

	// 查询用户信息
	var user models.User
	if err := uc.db.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "用户不存在",
		})
		return
	}

	// 构建响应数据
	userResponse := dto.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Avatar:    user.Avatar,
		Bio:       user.Bio,
		PostCount: user.PostCount,
		CreatedAt: user.CreatedAt,
	}

	c.JSON(http.StatusOK, gin.H{
		"user": userResponse,
	})
}

// UpdateProfile 更新用户个人信息
// @Summary 更新用户个人信息
// @Description 更新当前登录用户的个人信息
// @Tags 用户
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body UpdateProfileRequest true "更新信息"
// @Success 200 {object} gin.H "更新成功"
// @Failure 400 {object} gin.H "请求参数错误"
// @Failure 401 {object} gin.H "未授权"
// @Failure 500 {object} gin.H "服务器错误"
// @Router /api/profile [put]
func (uc *UserController) UpdateProfile(c *gin.Context) {
	var req dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "请求参数错误",
			"details": err.Error(),
		})
		return
	}

	// 从JWT中获取用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "未授权访问",
		})
		return
	}

	// 转换userID为uint
	userIDUint, ok := userID.(uint)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "无效的用户ID",
		})
		return
	}

	// 更新用户信息
	if err := uc.updateUserProfile(userIDUint, &req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "个人信息更新成功",
	})
}

// updateUserProfile 更新用户个人信息的内部方法
func (uc *UserController) updateUserProfile(userID uint, req *dto.UpdateProfileRequest) error {
	updates := make(map[string]interface{})

	if req.FirstName != nil {
		firstName := strings.TrimSpace(*req.FirstName)
		if len(firstName) > 50 {
			return fmt.Errorf("姓氏不能超过50个字符")
		}
		updates["first_name"] = firstName
	}

	if req.LastName != nil {
		lastName := strings.TrimSpace(*req.LastName)
		if len(lastName) > 50 {
			return fmt.Errorf("名字不能超过50个字符")
		}
		updates["last_name"] = lastName
	}

	if req.Avatar != nil {
		avatar := strings.TrimSpace(*req.Avatar)
		if len(avatar) > 255 {
			return fmt.Errorf("头像链接不能超过255个字符")
		}
		updates["avatar"] = avatar
	}

	if req.Bio != nil {
		bio := strings.TrimSpace(*req.Bio)
		if len(bio) > 500 {
			return fmt.Errorf("个人简介不能超过500个字符")
		}
		updates["bio"] = bio
	}

	// 添加更新时间
	updates["updated_at"] = time.Now()

	// 执行更新
	result := uc.db.Model(&models.User{}).Where("id = ?", userID).Updates(updates)
	if result.Error != nil {
		return fmt.Errorf("更新用户信息失败: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("用户信息未更新")
	}

	return nil
}

// 检查用户名是否可用
type CheckUsernameRequest struct {
	Username string `json:"username" binding:"required"`
}

// CheckUsername 检查用户名是否可用
// @Summary 检查用户名是否可用
// @Description 检查用户名是否已被注册
// @Tags 用户
// @Accept json
// @Produce json
// @Param request body CheckUsernameRequest true "用户名"
// @Success 200 {object} gin.H "检查结果"
// @Failure 400 {object} gin.H "请求参数错误"
// @Router /api/check-username [post]
func (uc *UserController) CheckUsername(c *gin.Context) {
	var req CheckUsernameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数错误",
		})
		return
	}

	var count int64
	uc.db.Model(&models.User{}).Where("username = ?", req.Username).Count(&count)

	c.JSON(http.StatusOK, gin.H{
		"available": count == 0,
		"message":   fmt.Sprintf("用户名 '%s' %s", req.Username, map[bool]string{true: "可用", false: "已被使用"}[count == 0]),
	})
}

// 检查邮箱是否可用
type CheckEmailRequest struct {
	Email string `json:"email" binding:"required,email"`
}

// CheckEmail 检查邮箱是否可用
// @Summary 检查邮箱是否可用
// @Description 检查邮箱是否已被注册
// @Tags 用户
// @Accept json
// @Produce json
// @Param request body CheckEmailRequest true "邮箱"
// @Success 200 {object} gin.H "检查结果"
// @Failure 400 {object} gin.H "请求参数错误"
// @Router /api/check-email [post]
func (uc *UserController) CheckEmail(c *gin.Context) {
	var req CheckEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数错误",
		})
		return
	}

	var count int64
	uc.db.Model(&models.User{}).Where("email = ?", req.Email).Count(&count)

	c.JSON(http.StatusOK, gin.H{
		"available": count == 0,
		"message":   fmt.Sprintf("邮箱 '%s' %s", req.Email, map[bool]string{true: "可用", false: "已被使用"}[count == 0]),
	})
}