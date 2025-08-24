package model

import (
	"time"
)

// Quote 报价模型
type Quote struct {
	ID          uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	ProjectID   uint      `json:"project_id" gorm:"not null;index"`
	QuoteNumber string    `json:"quote_number" gorm:"not null;unique;size:50"`
	Date        time.Time `json:"date" gorm:"not null;default:CURRENT_TIMESTAMP"`
	ValidUntil  *time.Time `json:"valid_until,omitempty"`
	Subtotal    float64   `json:"subtotal" gorm:"default:0.0"`
	GST         float64   `json:"gst" gorm:"default:0.0"`
	Total       float64   `json:"total" gorm:"default:0.0"`
	Details     string    `json:"details,omitempty" gorm:"type:text"`
	Status      string    `json:"status" gorm:"not null;default:'draft';check:status IN ('draft','sent','accepted','rejected')"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	// 关联关系
	Project *Project `json:"project,omitempty" gorm:"foreignKey:ProjectID;constraint:OnDelete:CASCADE"`
}

// TableName 指定表名
func (Quote) TableName() string {
	return "quotes"
}

// QuoteStatus 报价状态常量
const (
	QuoteStatusDraft    = "draft"
	QuoteStatusSent     = "sent"
	QuoteStatusAccepted = "accepted"
	QuoteStatusRejected = "rejected"
)

// CreateQuoteRequest 创建报价请求
type CreateQuoteRequest struct {
	ProjectID   uint       `json:"project_id" binding:"required"`
	QuoteNumber string     `json:"quote_number" binding:"required"`
	Date        *time.Time `json:"date,omitempty"`
	ValidUntil  *time.Time `json:"valid_until,omitempty"`
	Details     string     `json:"details,omitempty"`
	Status      string     `json:"status,omitempty"`
}

// UpdateQuoteRequest 更新报价请求
type UpdateQuoteRequest struct {
	QuoteNumber string     `json:"quote_number,omitempty"`
	Date        *time.Time `json:"date,omitempty"`
	ValidUntil  *time.Time `json:"valid_until,omitempty"`
	Details     string     `json:"details,omitempty"`
	Status      string     `json:"status,omitempty"`
}

// QuoteSearchRequest 报价搜索请求
type QuoteSearchRequest struct {
	ProjectID   *uint   `json:"project_id,omitempty"`
	Status      string  `json:"status,omitempty"`
	DateFrom    *time.Time `json:"date_from,omitempty"`
	DateTo      *time.Time `json:"date_to,omitempty"`
	QuoteNumber string  `json:"quote_number,omitempty"`
	Page        int     `json:"page,omitempty"`
	PageSize    int     `json:"page_size,omitempty"`
}

// QuoteResponse 报价响应
type QuoteResponse struct {
	*Quote
	ProjectName    string `json:"project_name,omitempty"`
	CustomerName   string `json:"customer_name,omitempty"`
}

// QuoteListResponse 报价列表响应
type QuoteListResponse struct {
	Quotes     []QuoteResponse `json:"quotes"`
	Total      int64           `json:"total"`
	Page       int             `json:"page"`
	PageSize   int             `json:"page_size"`
	TotalPages int             `json:"total_pages"`
}

// QuoteStats 报价统计
type QuoteStats struct {
	TotalQuotes     int64   `json:"total_quotes"`
	DraftQuotes     int64   `json:"draft_quotes"`
	SentQuotes      int64   `json:"sent_quotes"`
	AcceptedQuotes  int64   `json:"accepted_quotes"`
	RejectedQuotes  int64   `json:"rejected_quotes"`
	TotalValue      float64 `json:"total_value"`
	AcceptedValue   float64 `json:"accepted_value"`
	AverageValue    float64 `json:"average_value"`
}