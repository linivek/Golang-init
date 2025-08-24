package model

import (
	"time"
)

// Income 收入/支付记录模型
type Income struct {
	ID            uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	InvoiceID     uint      `json:"invoice_id" gorm:"not null;index"`
	Amount        float64   `json:"amount" gorm:"not null;default:0.0"`
	Date          time.Time `json:"date" gorm:"not null;default:CURRENT_TIMESTAMP"`
	PaymentMethod string    `json:"payment_method,omitempty" gorm:"check:payment_method IN ('cash','bank','credit','other')"`
	Notes         string    `json:"notes,omitempty" gorm:"type:text"`
	CreatedAt     time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	// 关联关系
	Invoice *Invoice `json:"invoice,omitempty" gorm:"foreignKey:InvoiceID;constraint:OnDelete:CASCADE"`
}

// TableName 指定表名
func (Income) TableName() string {
	return "incomes"
}

// PaymentMethod 支付方式常量
const (
	PaymentMethodCash   = "cash"
	PaymentMethodBank   = "bank"
	PaymentMethodCredit = "credit"
	PaymentMethodOther  = "other"
)

// CreateIncomeRequest 创建收入记录请求
type CreateIncomeRequest struct {
	InvoiceID     uint       `json:"invoice_id" binding:"required"`
	Amount        float64    `json:"amount" binding:"required,gt=0"`
	Date          *time.Time `json:"date,omitempty"`
	PaymentMethod string     `json:"payment_method,omitempty"`
	Notes         string     `json:"notes,omitempty"`
}

// UpdateIncomeRequest 更新收入记录请求
type UpdateIncomeRequest struct {
	Amount        *float64   `json:"amount,omitempty" binding:"omitempty,gt=0"`
	Date          *time.Time `json:"date,omitempty"`
	PaymentMethod string     `json:"payment_method,omitempty"`
	Notes         string     `json:"notes,omitempty"`
}

// IncomeSearchRequest 收入记录搜索请求
type IncomeSearchRequest struct {
	InvoiceID     *uint      `json:"invoice_id,omitempty"`
	PaymentMethod string     `json:"payment_method,omitempty"`
	DateFrom      *time.Time `json:"date_from,omitempty"`
	DateTo        *time.Time `json:"date_to,omitempty"`
	AmountMin     *float64   `json:"amount_min,omitempty"`
	AmountMax     *float64   `json:"amount_max,omitempty"`
	Page          int        `json:"page,omitempty"`
	PageSize      int        `json:"page_size,omitempty"`
}

// IncomeResponse 收入记录响应
type IncomeResponse struct {
	*Income
	InvoiceNumber string `json:"invoice_number,omitempty"`
	QuoteNumber   string `json:"quote_number,omitempty"`
	ProjectName   string `json:"project_name,omitempty"`
	CustomerName  string `json:"customer_name,omitempty"`
}

// IncomeListResponse 收入记录列表响应
type IncomeListResponse struct {
	Incomes    []IncomeResponse `json:"incomes"`
	Total      int64            `json:"total"`
	Page       int              `json:"page"`
	PageSize   int              `json:"page_size"`
	TotalPages int              `json:"total_pages"`
}

// IncomeStats 收入统计
type IncomeStats struct {
	TotalIncomes       int64                    `json:"total_incomes"`
	TotalAmount        float64                  `json:"total_amount"`
	AverageAmount      float64                  `json:"average_amount"`
	IncomesThisMonth   int64                    `json:"incomes_this_month"`
	AmountThisMonth    float64                  `json:"amount_this_month"`
	PaymentMethodStats map[string]PaymentStats `json:"payment_method_stats"`
	MonthlyStats       []MonthlyIncomeStats     `json:"monthly_stats"`
}

// PaymentStats 支付方式统计
type PaymentStats struct {
	Count  int64   `json:"count"`
	Amount float64 `json:"amount"`
}

// MonthlyIncomeStats 月度收入统计
type MonthlyIncomeStats struct {
	Year   int     `json:"year"`
	Month  int     `json:"month"`
	Count  int64   `json:"count"`
	Amount float64 `json:"amount"`
}

// GetPaymentMethodDisplay 获取支付方式显示名称
func GetPaymentMethodDisplay(method string) string {
	switch method {
	case PaymentMethodCash:
		return "现金"
	case PaymentMethodBank:
		return "银行转账"
	case PaymentMethodCredit:
		return "信用卡"
	case PaymentMethodOther:
		return "其他"
	default:
		return "未知"
	}
}