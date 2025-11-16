package routes

import (
	"blog.io/controllers"
	"blog.io/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupCommentRoutes(router *gin.RouterGroup, db *gorm.DB) {
	commentController := controllers.NewCommentController(db)
	
	comments := router.Group("/comments")
	{
		comments.GET("", commentController.GetComments) // 公开可访问
		
		// 需要认证的路由
		authComments := comments.Group("")
		authComments.Use(middleware.AuthMiddleware())
		{
			authComments.POST("", commentController.CreateComment)
			authComments.DELETE("/:id", commentController.DeleteComment)
		}
		
	}
}