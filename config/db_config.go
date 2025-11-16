package config

import (
	"fmt"
	"log"
	"os"

	"blog.io/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func GetDbConn() (*gorm.DB ,error) {
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "lhy")
	password := getEnv("DB_PASSWORD", "Abc1234%")
	dbname := getEnv("DB_NAME", "pgdb")

	// PostgreSQL 数据库连接配置
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Shanghai", host, user, password, dbname, port)
	// 连接数据库
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	fmt.Println("Successfully connected to PostgreSQL database!")

	// 自动迁移创建表
	err = db.AutoMigrate(&models.User{}, &models.Post{}, &models.Comment{})
	if err != nil {
		log.Fatal("Failed to auto migrate tables:", err)
	}
	return db, nil

}

// 获取环境变量中数据库的配置
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
