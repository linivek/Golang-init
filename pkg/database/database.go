package database

import (
	"backend-app/config"
	"backend-app/pkg/logger"
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
)

var DB *gorm.DB

// InitDatabase 初始化数据库连接
func InitDatabase() error {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=Asia/Shanghai",
		config.AppConfig.Database.Host,
		config.AppConfig.Database.Username,
		config.AppConfig.Database.Password,
		config.AppConfig.Database.Database,
		config.AppConfig.Database.Port,
		config.AppConfig.Database.SSLMode,
	)

	logger.Info("Attempting to connect to database with DSN: " + fmt.Sprintf("host=%s user=%s dbname=%s port=%s sslmode=%s",
		config.AppConfig.Database.Host,
		config.AppConfig.Database.Username,
		config.AppConfig.Database.Database,
		config.AppConfig.Database.Port,
		config.AppConfig.Database.SSLMode,
	))

	// 配置 GORM 日志级别
	var gormLogLevel gormLogger.LogLevel
	switch config.AppConfig.Logger.Level {
	case "debug":
		gormLogLevel = gormLogger.Info
	case "info":
		gormLogLevel = gormLogger.Warn
	default:
		gormLogLevel = gormLogger.Error
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormLogger.Default.LogMode(gormLogLevel),
	})
	if err != nil {
		logger.Error("Failed to connect to database: " + err.Error())
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	// 测试数据库连接
	sqlDB, err := db.DB()
	if err != nil {
		logger.Error("Failed to get underlying sql.DB: " + err.Error())
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	// 测试连接
	if err := sqlDB.Ping(); err != nil {
		logger.Error("Failed to ping database: " + err.Error())
		return fmt.Errorf("failed to ping database: %w", err)
	}

	// 设置连接池参数
	sqlDB.SetMaxIdleConns(10)  // 最大空闲连接数
	sqlDB.SetMaxOpenConns(100) // 最大打开连接数

	DB = db
	logger.Info("Database connected successfully")
	return nil
}

// GetDB 获取数据库实例
func GetDB() *gorm.DB {
	return DB
}

// CloseDatabase 关闭数据库连接
func CloseDatabase() error {
	if DB != nil {
		sqlDB, err := DB.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}
	return nil
}