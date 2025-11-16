package routes

import (
	"blog.io/controllers"
	"blog.io/middleware"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SetupPostRoutes 设置文章路由
func SetupPostRoutes(router *gin.RouterGroup, db *gorm.DB) {
	postController := controllers.NewPostController(db)

	// 公开路由（不需要认证）
	router.GET("/posts", postController.GetPosts)
	router.GET("/posts/:id", postController.GetPostDetail)

	// 需要认证的路由
	auth := router.Group("")
	auth.Use(middleware.AuthMiddleware())
	{
		auth.POST("/posts/create", postController.CreatePost)
		auth.PUT("/posts/:id", postController.UpdatePost)
		auth.DELETE("/posts/:id", postController.DeletePost)
		auth.GET("/my-posts", postController.GetUserPosts)
	}
}
