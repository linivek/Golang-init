package database

import (
	"backend-app/internal/model"
	"backend-app/pkg/logger"
	"fmt"
)

// AutoMigrate 自动迁移数据库表结构
func AutoMigrate() error {
	if DB == nil {
		logger.Error("Database connection is nil, cannot perform migration")
		return fmt.Errorf("database connection is nil")
	}

	logger.Info("Starting database migration...")

	// 自动迁移用户表
	logger.Info("Migrating User table...")
	if err := DB.AutoMigrate(&model.User{}); err != nil {
		logger.Error("Failed to migrate User table: " + err.Error())
		return err
	}
	logger.Info("User table migration completed")

	// 自动迁移客户表
	logger.Info("Migrating Customer table...")
	if err := DB.AutoMigrate(&model.Customer{}); err != nil {
		logger.Error("Failed to migrate Customer table: " + err.Error())
		return err
	}
	logger.Info("Customer table migration completed")

	// 自动迁移项目表
	logger.Info("Migrating Project table...")
	if err := DB.AutoMigrate(&model.Project{}); err != nil {
		logger.Error("Failed to migrate Project table: " + err.Error())
		return err
	}
	logger.Info("Project table migration completed")

	// 自动迁移子项表
	logger.Info("Migrating LineItem table...")
	if err := DB.AutoMigrate(&model.LineItem{}); err != nil {
		logger.Error("Failed to migrate LineItem table: " + err.Error())
		return err
	}
	logger.Info("LineItem table migration completed")

	// 自动迁移报价表
	logger.Info("Migrating Quote table...")
	if err := DB.AutoMigrate(&model.Quote{}); err != nil {
		logger.Error("Failed to migrate Quote table: " + err.Error())
		return err
	}
	logger.Info("Quote table migration completed")

	// 自动迁移发票表
	logger.Info("Migrating Invoice table...")
	if err := DB.AutoMigrate(&model.Invoice{}); err != nil {
		logger.Error("Failed to migrate Invoice table: " + err.Error())
		return err
	}
	logger.Info("Invoice table migration completed")

	// 自动迁移收入表
	logger.Info("Migrating Income table...")
	if err := DB.AutoMigrate(&model.Income{}); err != nil {
		logger.Error("Failed to migrate Income table: " + err.Error())
		return err
	}
	logger.Info("Income table migration completed")

	// 自动迁移支出表
	logger.Info("Migrating Expense table...")
	if err := DB.AutoMigrate(&model.Expense{}); err != nil {
		logger.Error("Failed to migrate Expense table: " + err.Error())
		return err
	}
	logger.Info("Expense table migration completed")

	// 验证表是否创建成功
	if DB.Migrator().HasTable(&model.User{}) {
		logger.Info("User table exists in database")
	} else {
		logger.Error("User table does not exist after migration")
		return fmt.Errorf("user table was not created")
	}

	if DB.Migrator().HasTable(&model.Customer{}) {
		logger.Info("Customer table exists in database")
	} else {
		logger.Error("Customer table does not exist after migration")
		return fmt.Errorf("customer table was not created")
	}

	if DB.Migrator().HasTable(&model.Project{}) {
		logger.Info("Project table exists in database")
	} else {
		logger.Error("Project table does not exist after migration")
		return fmt.Errorf("project table was not created")
	}

	if DB.Migrator().HasTable(&model.LineItem{}) {
		logger.Info("LineItem table exists in database")
	} else {
		logger.Error("LineItem table does not exist after migration")
		return fmt.Errorf("lineitem table was not created")
	}

	if DB.Migrator().HasTable(&model.Quote{}) {
		logger.Info("Quote table exists in database")
	} else {
		logger.Error("Quote table does not exist after migration")
		return fmt.Errorf("quote table was not created")
	}

	if DB.Migrator().HasTable(&model.Invoice{}) {
		logger.Info("Invoice table exists in database")
	} else {
		logger.Error("Invoice table does not exist after migration")
		return fmt.Errorf("invoice table was not created")
	}

	if DB.Migrator().HasTable(&model.Income{}) {
		logger.Info("Income table exists in database")
	} else {
		logger.Error("Income table does not exist after migration")
		return fmt.Errorf("income table was not created")
	}

	if DB.Migrator().HasTable(&model.Expense{}) {
		logger.Info("Expense table exists in database")
	} else {
		logger.Error("Expense table does not exist after migration")
		return fmt.Errorf("expense table was not created")
	}

	logger.Info("Database migration completed successfully")
	return nil
}