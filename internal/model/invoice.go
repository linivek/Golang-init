package model

import (
	"time"
)

// Invoice 发票模型
type Invoice struct {
	ID            uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	QuoteID       uint      `json:"quote_id" gorm:"not null;index"`
	InvoiceNumber string    `json:"invoice_number" gorm:"not null;unique;size:50"`
	IssuedDate    time.Time `json:"issued_date" gorm:"not null;default:CURRENT_TIMESTAMP"`
	DueDate       *time.Time `json:"due_date,omitempty"`
	Amount        float64   `json:"amount" gorm:"not null;default:0.0"`
	PaidAmount    float64   `json:"paid_amount" gorm:"default:0.0"`
	Status        string    `json:"status" gorm:"not null;default:'unpaid';check:status IN ('unpaid','partially_paid','paid','overdue')"`
	Notes         string    `json:"notes,omitempty" gorm:"type:text"`
	CreatedAt     time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	// 关联关系
	Quote   *Quote   `json:"quote,omitempty" gorm:"foreignKey:QuoteID;constraint:OnDelete:CASCADE"`
	Incomes []Income `json:"incomes,omitempty" gorm:"foreignKey:InvoiceID"`
}

// TableName 指定表名
func (Invoice) TableName() string {
	return "invoices"
}

// InvoiceStatus 发票状态常量
const (
	InvoiceStatusUnpaid        = "unpaid"
	InvoiceStatusPartiallyPaid = "partially_paid"
	InvoiceStatusPaid          = "paid"
	InvoiceStatusOverdue       = "overdue"
)

// CreateInvoiceRequest 创建发票请求
type CreateInvoiceRequest struct {
	QuoteID       uint       `json:"quote_id" binding:"required"`
	InvoiceNumber string     `json:"invoice_number,omitempty"`
	IssuedDate    *time.Time `json:"issued_date,omitempty"`
	DueDate       *time.Time `json:"due_date,omitempty"`
	Amount        *float64   `json:"amount,omitempty"`
	Notes         string     `json:"notes,omitempty"`
}

// UpdateInvoiceRequest 更新发票请求
type UpdateInvoiceRequest struct {
	InvoiceNumber string     `json:"invoice_number,omitempty"`
	IssuedDate    *time.Time `json:"issued_date,omitempty"`
	DueDate       *time.Time `json:"due_date,omitempty"`
	Amount        *float64   `json:"amount,omitempty"`
	Notes         string     `json:"notes,omitempty"`
}

// InvoiceSearchRequest 发票搜索请求
type InvoiceSearchRequest struct {
	QuoteID       *uint      `json:"quote_id,omitempty"`
	Status        string     `json:"status,omitempty"`
	IssuedFrom    *time.Time `json:"issued_from,omitempty"`
	IssuedTo      *time.Time `json:"issued_to,omitempty"`
	DueFrom       *time.Time `json:"due_from,omitempty"`
	DueTo         *time.Time `json:"due_to,omitempty"`
	InvoiceNumber string     `json:"invoice_number,omitempty"`
	Page          int        `json:"page,omitempty"`
	PageSize      int        `json:"page_size,omitempty"`
}

// InvoiceResponse 发票响应
type InvoiceResponse struct {
	*Invoice
	QuoteNumber   string  `json:"quote_number,omitempty"`
	ProjectName   string  `json:"project_name,omitempty"`
	CustomerName  string  `json:"customer_name,omitempty"`
	RemainingAmount float64 `json:"remaining_amount"`
	IsOverdue     bool    `json:"is_overdue"`
}

// InvoiceListResponse 发票列表响应
type InvoiceListResponse struct {
	Invoices   []InvoiceResponse `json:"invoices"`
	Total      int64             `json:"total"`
	Page       int               `json:"page"`
	PageSize   int               `json:"page_size"`
	TotalPages int               `json:"total_pages"`
}

// InvoiceStats 发票统计
type InvoiceStats struct {
	TotalInvoices        int64   `json:"total_invoices"`
	UnpaidInvoices       int64   `json:"unpaid_invoices"`
	PartiallyPaidInvoices int64   `json:"partially_paid_invoices"`
	PaidInvoices         int64   `json:"paid_invoices"`
	OverdueInvoices      int64   `json:"overdue_invoices"`
	TotalAmount          float64 `json:"total_amount"`
	PaidAmount           float64 `json:"paid_amount"`
	UnpaidAmount         float64 `json:"unpaid_amount"`
	OverdueAmount        float64 `json:"overdue_amount"`
}

// GetRemainingAmount 获取剩余未支付金额
func (i *Invoice) GetRemainingAmount() float64 {
	return i.Amount - i.PaidAmount
}

// IsOverdueNow 检查是否逾期
func (i *Invoice) IsOverdueNow() bool {
	if i.DueDate == nil {
		return false
	}
	return time.Now().After(*i.DueDate) && i.Status != InvoiceStatusPaid
}

// GetStatusDisplay 获取状态显示名称
func GetInvoiceStatusDisplay(status string) string {
	switch status {
	case InvoiceStatusUnpaid:
		return "未支付"
	case InvoiceStatusPartiallyPaid:
		return "部分支付"
	case InvoiceStatusPaid:
		return "已支付"
	case InvoiceStatusOverdue:
		return "逾期"
	default:
		return "未知状态"
	}
}