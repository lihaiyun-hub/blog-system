package routes

import (
	"blog.io/controllers"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SetupUserRoutes 设置用户路由
func SetupUserRoutes(router *gin.RouterGroup, db *gorm.DB) {
	userController := controllers.NewUserController(db)

	// 公开路由（不需要认证）
	router.POST("/register", userController.Register)
	router.POST("/login", userController.Login)
	router.POST("/check-username", userController.CheckUsername)
	router.POST("/check-email", userController.CheckUsername) // 可以复用
}