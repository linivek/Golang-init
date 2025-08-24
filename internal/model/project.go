package model

import (
	"time"
)

// Project 项目模型
type Project struct {
	ID          int       `json:"id" gorm:"primaryKey;autoIncrement" example:"1"`
	CustomerID  int       `json:"customer_id" gorm:"not null;constraint:OnDelete:CASCADE" example:"1"`
	Name        string    `json:"name" gorm:"not null" binding:"required" example:"厨房装修项目"`
	Description string    `json:"description" example:"包括橱柜安装、瓷砖铺设、水电改造"`
	StartDate   *time.Time `json:"start_date" example:"2024-01-15T00:00:00Z"`
	EndDate     *time.Time `json:"end_date" example:"2024-02-15T00:00:00Z"`
	Status      string    `json:"status" gorm:"not null;default:'pending';check:status IN ('pending', 'ongoing', 'completed')" example:"pending"`
	TotalCost   float64   `json:"total_cost" gorm:"default:0.0" example:"2500.50"`
	Subtotal    float64   `json:"subtotal" gorm:"default:0.0" example:"2273.18"`
	GST         float64   `json:"gst" gorm:"default:0.0" example:"227.32"`
	CreatedAt   time.Time `json:"created_at" gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"default:CURRENT_TIMESTAMP"`
	
	// 关联关系
	Customer  Customer   `json:"customer" gorm:"foreignKey:CustomerID"`
	LineItems []LineItem `json:"line_items" gorm:"foreignKey:ProjectID"`
}

// ProjectCreateRequest 创建项目请求
type ProjectCreateRequest struct {
	CustomerID  int        `json:"customer_id" binding:"required" example:"1"`
	Name        string     `json:"name" binding:"required" example:"厨房装修项目"`
	Description string     `json:"description" example:"包括橱柜安装、瓷砖铺设、水电改造"`
	StartDate   *time.Time `json:"start_date" example:"2024-01-15T00:00:00Z"`
	EndDate     *time.Time `json:"end_date" example:"2024-02-15T00:00:00Z"`
	Status      string     `json:"status" binding:"omitempty,oneof=pending ongoing completed" example:"pending"`
	TotalCost   float64    `json:"total_cost" example:"2500.50"`
	Subtotal    float64    `json:"subtotal" example:"2273.18"`
	GST         float64    `json:"gst" example:"227.32"`
}

// ProjectUpdateRequest 更新项目请求
type ProjectUpdateRequest struct {
	Name        string     `json:"name" example:"厨房装修项目"`
	Description string     `json:"description" example:"包括橱柜安装、瓷砖铺设、水电改造"`
	StartDate   *time.Time `json:"start_date" example:"2024-01-15T00:00:00Z"`
	EndDate     *time.Time `json:"end_date" example:"2024-02-15T00:00:00Z"`
	Status      string     `json:"status" binding:"omitempty,oneof=pending ongoing completed" example:"ongoing"`
	TotalCost   float64    `json:"total_cost" example:"2500.50"`
	Subtotal    float64    `json:"subtotal" example:"2273.18"`
	GST         float64    `json:"gst" example:"227.32"`
}

// ProjectSearchRequest 项目搜索请求
type ProjectSearchRequest struct {
	CustomerID int    `form:"customer_id" example:"1"`
	Name       string `form:"name" example:"厨房"`
	Status     string `form:"status" example:"pending"`
	Page       int    `form:"page" example:"1"`
	Limit      int    `form:"limit" example:"10"`
}

// ProjectResponse 项目响应
type ProjectResponse struct {
	ID          int                `json:"id" example:"1"`
	CustomerID  int                `json:"customer_id" example:"1"`
	Name        string             `json:"name" example:"厨房装修项目"`
	Description string             `json:"description" example:"包括橱柜安装、瓷砖铺设、水电改造"`
	StartDate   *time.Time         `json:"start_date" example:"2024-01-15T00:00:00Z"`
	EndDate     *time.Time         `json:"end_date" example:"2024-02-15T00:00:00Z"`
	Status      string             `json:"status" example:"pending"`
	TotalCost   float64            `json:"total_cost" example:"2500.50"`
	Subtotal    float64            `json:"subtotal" example:"2273.18"`
	GST         float64            `json:"gst" example:"227.32"`
	CreatedAt   time.Time          `json:"created_at" example:"2024-01-01T00:00:00Z"`
	UpdatedAt   time.Time          `json:"updated_at" example:"2024-01-01T00:00:00Z"`
	Customer    CustomerResponse   `json:"customer"`
	LineItems   []LineItemResponse `json:"line_items"`
}

// ProjectListResponse 项目列表响应
type ProjectListResponse struct {
	Projects []ProjectResponse `json:"projects"`
	Total    int64             `json:"total" example:"50"`
	Page     int               `json:"page" example:"1"`
	Limit    int               `json:"limit" example:"10"`
	Pages    int               `json:"pages" example:"5"`
}

// ProjectStats 项目统计
type ProjectStats struct {
	TotalProjects     int64 `json:"total_projects" example:"50"`
	PendingProjects   int64 `json:"pending_projects" example:"15"`
	OngoingProjects   int64 `json:"ongoing_projects" example:"20"`
	CompletedProjects int64 `json:"completed_projects" example:"15"`
	ProjectsThisMonth int64 `json:"projects_this_month" example:"8"`
	RecentProjects    []ProjectResponse `json:"recent_projects"`
}

// 项目状态常量
const (
	ProjectStatusPending   = "pending"
	ProjectStatusOngoing   = "ongoing"
	ProjectStatusCompleted = "completed"
)

// TableName 指定表名
func (Project) TableName() string {
	return "projects"
}

// IsValidStatus 检查项目状态是否有效
func IsValidProjectStatus(status string) bool {
	return status == ProjectStatusPending || 
		   status == ProjectStatusOngoing || 
		   status == ProjectStatusCompleted
}

// GetStatusDisplay 获取状态显示名称
func GetProjectStatusDisplay(status string) string {
	switch status {
	case ProjectStatusPending:
		return "待开始"
	case ProjectStatusOngoing:
		return "进行中"
	case ProjectStatusCompleted:
		return "已完成"
	default:
		return "未知状态"
	}
}