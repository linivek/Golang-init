package model

import (
	"time"
)

// Expense 支出模型
type Expense struct {
	ID          uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	ProjectID   uint      `json:"project_id" gorm:"not null;index"`
	Category    string    `json:"category,omitempty" gorm:"check:category IN ('material','tool','other')"`
	Amount      float64   `json:"amount" gorm:"not null;default:0.0"`
	Date        time.Time `json:"date" gorm:"not null;default:CURRENT_TIMESTAMP"`
	Supplier    string    `json:"supplier,omitempty" gorm:"size:255"`
	Description string    `json:"description,omitempty" gorm:"type:text"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	// 关联关系
	Project *Project `json:"project,omitempty" gorm:"foreignKey:ProjectID;constraint:OnDelete:CASCADE"`
}

// TableName 指定表名
func (Expense) TableName() string {
	return "expenses"
}

// ExpenseCategory 支出类别常量
const (
	ExpenseCategoryMaterial = "material"
	ExpenseCategoryTool     = "tool"
	ExpenseCategoryOther    = "other"
)

// CreateExpenseRequest 创建支出请求
type CreateExpenseRequest struct {
	ProjectID   uint       `json:"project_id" binding:"required"`
	Category    string     `json:"category,omitempty"`
	Amount      float64    `json:"amount" binding:"required,gt=0"`
	Date        *time.Time `json:"date,omitempty"`
	Supplier    string     `json:"supplier,omitempty"`
	Description string     `json:"description,omitempty"`
}

// UpdateExpenseRequest 更新支出请求
type UpdateExpenseRequest struct {
	Category    string     `json:"category,omitempty"`
	Amount      *float64   `json:"amount,omitempty" binding:"omitempty,gt=0"`
	Date        *time.Time `json:"date,omitempty"`
	Supplier    string     `json:"supplier,omitempty"`
	Description string     `json:"description,omitempty"`
}

// ExpenseSearchRequest 支出搜索请求
type ExpenseSearchRequest struct {
	ProjectID   *uint      `json:"project_id,omitempty"`
	Category    string     `json:"category,omitempty"`
	Supplier    string     `json:"supplier,omitempty"`
	DateFrom    *time.Time `json:"date_from,omitempty"`
	DateTo      *time.Time `json:"date_to,omitempty"`
	AmountMin   *float64   `json:"amount_min,omitempty"`
	AmountMax   *float64   `json:"amount_max,omitempty"`
	Description string     `json:"description,omitempty"`
	Page        int        `json:"page,omitempty"`
	PageSize    int        `json:"page_size,omitempty"`
}

// ExpenseResponse 支出响应
type ExpenseResponse struct {
	*Expense
	ProjectName  string `json:"project_name,omitempty"`
	CustomerName string `json:"customer_name,omitempty"`
}

// ExpenseListResponse 支出列表响应
type ExpenseListResponse struct {
	Expenses   []ExpenseResponse `json:"expenses"`
	Total      int64             `json:"total"`
	Page       int               `json:"page"`
	PageSize   int               `json:"page_size"`
	TotalPages int               `json:"total_pages"`
}

// ExpenseStats 支出统计
type ExpenseStats struct {
	TotalExpenses       int64                      `json:"total_expenses"`
	TotalAmount         float64                    `json:"total_amount"`
	AverageAmount       float64                    `json:"average_amount"`
	ExpensesThisMonth   int64                      `json:"expenses_this_month"`
	AmountThisMonth     float64                    `json:"amount_this_month"`
	CategoryStats       map[string]CategoryStats   `json:"category_stats"`
	SupplierStats       []SupplierStats            `json:"supplier_stats"`
	MonthlyStats        []MonthlyExpenseStats      `json:"monthly_stats"`
	ProjectExpenseStats []ProjectExpenseStats      `json:"project_expense_stats"`
}

// CategoryStats 类别统计
type CategoryStats struct {
	Count  int64   `json:"count"`
	Amount float64 `json:"amount"`
}

// SupplierStats 供应商统计
type SupplierStats struct {
	Supplier string  `json:"supplier"`
	Count    int64   `json:"count"`
	Amount   float64 `json:"amount"`
}

// MonthlyExpenseStats 月度支出统计
type MonthlyExpenseStats struct {
	Year   int     `json:"year"`
	Month  int     `json:"month"`
	Count  int64   `json:"count"`
	Amount float64 `json:"amount"`
}

// ProjectExpenseStats 项目支出统计
type ProjectExpenseStats struct {
	ProjectID    uint    `json:"project_id"`
	ProjectName  string  `json:"project_name"`
	CustomerName string  `json:"customer_name"`
	Count        int64   `json:"count"`
	Amount       float64 `json:"amount"`
}

// GetCategoryDisplay 获取类别显示名称
func GetExpenseCategoryDisplay(category string) string {
	switch category {
	case ExpenseCategoryMaterial:
		return "材料"
	case ExpenseCategoryTool:
		return "工具"
	case ExpenseCategoryOther:
		return "其他"
	default:
		return "未分类"
	}
}