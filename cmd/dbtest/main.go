package main

import (
	"backend-app/config"
	"backend-app/pkg/database"
	"backend-app/pkg/logger"
	"fmt"
	"log"

	"github.com/joho/godotenv"
)

func main() {
	// 加载环境变量
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// 加载配置
	if err := config.LoadConfig(); err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// 初始化日志
	logger.Init("debug", "json")

	// 测试数据库连接
	logger.Info("Testing database connection...")
	if err := database.InitDatabase(); err != nil {
		log.Fatal("Failed to initialize database:", err)
	}

	// 测试数据库迁移
	logger.Info("Testing database migration...")
	if err := database.AutoMigrate(); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	// 测试数据库查询
	db := database.GetDB()
	if db != nil {
		logger.Info("Database connection test successful")
		
		// 检查表是否存在
		if db.Migrator().HasTable("users") {
			logger.Info("Users table exists")
		} else {
			logger.Error("Users table does not exist")
		}
		
		// 获取表信息
		var tableCount int64
		db.Raw("SELECT COUNT(*) FROM information_schema.tables WHERE table_name = 'users'").Scan(&tableCount)
		logger.Info(fmt.Sprintf("Users table count in schema: %d", tableCount))
	}

	logger.Info("Database test completed")
}