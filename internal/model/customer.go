package model

import (
	"time"
)

// Customer 客户模型
type Customer struct {
	ID        int       `json:"id" gorm:"primaryKey;autoIncrement" example:"1"`
	Name      string    `json:"name" gorm:"not null" binding:"required" example:"张三"`
	Phone     string    `json:"phone" gorm:"unique" example:"13800138000"`
	Email     string    `json:"email" gorm:"unique" example:"zhangsan@example.com"`
	Address   string    `json:"address" example:"北京市朝阳区某某街道123号"`
	Notes     string    `json:"notes" example:"VIP客户，优先处理"`
	CreatedAt time.Time `json:"created_at" gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt time.Time `json:"updated_at" gorm:"default:CURRENT_TIMESTAMP"`
}

// CustomerCreateRequest 创建客户请求
type CustomerCreateRequest struct {
	Name    string `json:"name" binding:"required" example:"张三"`
	Phone   string `json:"phone" example:"13800138000"`
	Email   string `json:"email" example:"zhangsan@example.com"`
	Address string `json:"address" example:"北京市朝阳区某某街道123号"`
	Notes   string `json:"notes" example:"VIP客户，优先处理"`
}

// CustomerUpdateRequest 更新客户请求
type CustomerUpdateRequest struct {
	Name    string `json:"name" example:"张三"`
	Phone   string `json:"phone" example:"13800138000"`
	Email   string `json:"email" example:"zhangsan@example.com"`
	Address string `json:"address" example:"北京市朝阳区某某街道123号"`
	Notes   string `json:"notes" example:"VIP客户，优先处理"`
}

// CustomerSearchRequest 客户搜索请求
type CustomerSearchRequest struct {
	Name    string `form:"name" example:"张"`
	Phone   string `form:"phone" example:"138"`
	Email   string `form:"email" example:"zhang"`
	Address string `form:"address" example:"北京"`
	Page    int    `form:"page" example:"1"`
	Limit   int    `form:"limit" example:"10"`
}

// CustomerResponse 客户响应
type CustomerResponse struct {
	ID        int       `json:"id" example:"1"`
	Name      string    `json:"name" example:"张三"`
	Phone     string    `json:"phone" example:"13800138000"`
	Email     string    `json:"email" example:"zhangsan@example.com"`
	Address   string    `json:"address" example:"北京市朝阳区某某街道123号"`
	Notes     string    `json:"notes" example:"VIP客户，优先处理"`
	CreatedAt time.Time `json:"created_at" example:"2024-01-01T00:00:00Z"`
	UpdatedAt time.Time `json:"updated_at" example:"2024-01-01T00:00:00Z"`
}

// CustomerListResponse 客户列表响应
type CustomerListResponse struct {
	Customers []CustomerResponse `json:"customers"`
	Total     int64              `json:"total" example:"100"`
	Page      int                `json:"page" example:"1"`
	Limit     int                `json:"limit" example:"10"`
	Pages     int                `json:"pages" example:"10"`
}

// CustomerStats 客户统计
type CustomerStats struct {
	TotalCustomers   int64 `json:"total_customers" example:"150"`
	NewThisMonth     int64 `json:"new_this_month" example:"12"`
	WithPhone        int64 `json:"with_phone" example:"120"`
	WithEmail        int64 `json:"with_email" example:"100"`
	WithAddress      int64 `json:"with_address" example:"80"`
	RecentCustomers  []CustomerResponse `json:"recent_customers"`
}

// TableName 指定表名
func (Customer) TableName() string {
	return "customers"
}