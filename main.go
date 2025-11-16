package main

import (
	"log"

	"blog.io/routes"
	"blog.io/config"
	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化数据库
	db, err := config.GetDbConn()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// 创建Gin实例
	r := gin.Default()

	// 设置全局中间件
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	// 设置API路由组
	api := r.Group("/api")
	{
		routes.SetupUserRoutes(api, db)
		// 可以添加其他路由组
		routes.SetupPostRoutes(api, db)
		routes.SetupCommentRoutes(api, db)
	}

	// 健康检查端点
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// 启动服务器
	log.Println("Server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}