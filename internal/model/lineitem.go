package model

import (
	"time"
	"gorm.io/gorm"
)

// LineItem 项目子项模型
type LineItem struct {
	ID          int       `json:"id" gorm:"primaryKey;autoIncrement" example:"1"`
	ProjectID   int       `json:"project_id" gorm:"not null;constraint:OnDelete:CASCADE" example:"1"`
	Description string    `json:"description" gorm:"not null" binding:"required" example:"Replace Entrance Door"`
	Category    string    `json:"category" gorm:"check:category IN ('material', 'labor', 'other')" example:"material"`
	Quantity    float64   `json:"quantity" gorm:"not null;default:1.0" example:"2.0"`
	UnitPrice   float64   `json:"unit_price" gorm:"not null;default:0.0" example:"850.00"`
	TotalPrice  float64   `json:"total_price" gorm:"<-:false" example:"1700.00"` // 计算字段，只读
	Notes       string    `json:"notes" example:"High quality wooden door with glass panel"`
	CreatedAt   time.Time `json:"created_at" gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"default:CURRENT_TIMESTAMP"`
	
	// 关联关系
	Project Project `json:"project" gorm:"foreignKey:ProjectID"`
}

// LineItemCreateRequest 创建子项请求
type LineItemCreateRequest struct {
	ProjectID   int     `json:"project_id" binding:"required" example:"1"`
	Description string  `json:"description" binding:"required" example:"Replace Entrance Door"`
	Category    string  `json:"category" binding:"omitempty,oneof=material labor other" example:"material"`
	Quantity    float64 `json:"quantity" binding:"required,gt=0" example:"2.0"`
	UnitPrice   float64 `json:"unit_price" binding:"required,gte=0" example:"850.00"`
	Notes       string  `json:"notes" example:"High quality wooden door with glass panel"`
}

// LineItemUpdateRequest 更新子项请求
type LineItemUpdateRequest struct {
	Description string  `json:"description" example:"Replace Entrance Door"`
	Category    string  `json:"category" binding:"omitempty,oneof=material labor other" example:"material"`
	Quantity    float64 `json:"quantity" binding:"omitempty,gt=0" example:"2.0"`
	UnitPrice   float64 `json:"unit_price" binding:"omitempty,gte=0" example:"850.00"`
	Notes       string  `json:"notes" example:"High quality wooden door with glass panel"`
}

// LineItemResponse 子项响应
type LineItemResponse struct {
	ID          int     `json:"id" example:"1"`
	ProjectID   int     `json:"project_id" example:"1"`
	Description string  `json:"description" example:"Replace Entrance Door"`
	Category    string  `json:"category" example:"material"`
	Quantity    float64 `json:"quantity" example:"2.0"`
	UnitPrice   float64 `json:"unit_price" example:"850.00"`
	TotalPrice  float64 `json:"total_price" example:"1700.00"`
	Notes       string  `json:"notes" example:"High quality wooden door with glass panel"`
	CreatedAt   time.Time `json:"created_at" example:"2024-01-01T00:00:00Z"`
	UpdatedAt   time.Time `json:"updated_at" example:"2024-01-01T00:00:00Z"`
}

// LineItemListResponse 子项列表响应
type LineItemListResponse struct {
	LineItems []LineItemResponse `json:"line_items"`
	Total     int64              `json:"total" example:"25"`
	Page      int                `json:"page" example:"1"`
	Limit     int                `json:"limit" example:"10"`
	Pages     int                `json:"pages" example:"3"`
}

// LineItemSearchRequest 子项搜索请求
type LineItemSearchRequest struct {
	ProjectID   int    `form:"project_id" example:"1"`
	Description string `form:"description" example:"door"`
	Category    string `form:"category" example:"material"`
	Page        int    `form:"page" example:"1"`
	Limit       int    `form:"limit" example:"10"`
}

// 子项分类常量
const (
	LineItemCategoryMaterial = "material"
	LineItemCategoryLabor    = "labor"
	LineItemCategoryOther    = "other"
)

// TableName 指定表名
func (LineItem) TableName() string {
	return "line_items"
}

// IsValidCategory 检查分类是否有效
func IsValidLineItemCategory(category string) bool {
	return category == LineItemCategoryMaterial || 
		   category == LineItemCategoryLabor || 
		   category == LineItemCategoryOther
}

// GetCategoryDisplay 获取分类显示名称
func GetLineItemCategoryDisplay(category string) string {
	switch category {
	case LineItemCategoryMaterial:
		return "材料费"
	case LineItemCategoryLabor:
		return "人工费"
	case LineItemCategoryOther:
		return "其他费用"
	default:
		return "未知分类"
	}
}

// CalculateTotalPrice 计算总价
func (li *LineItem) CalculateTotalPrice() float64 {
	return li.Quantity * li.UnitPrice
}

// BeforeSave GORM 钩子 - 保存前计算总价
func (li *LineItem) BeforeSave(tx *gorm.DB) error {
	li.TotalPrice = li.CalculateTotalPrice()
	return nil
}

// BeforeUpdate GORM 钩子 - 更新前计算总价
func (li *LineItem) BeforeUpdate(tx *gorm.DB) error {
	li.TotalPrice = li.CalculateTotalPrice()
	return nil
}