package repository

import (
	"backend-app/internal/model"
	"database/sql"
	"time"

	"gorm.io/gorm"
)

// InvoiceRepository 发票仓储接口
type InvoiceRepository interface {
	Create(invoice *model.Invoice) error
	GetByID(id uint) (*model.Invoice, error)
	GetByInvoiceNumber(invoiceNumber string) (*model.Invoice, error)
	Update(invoice *model.Invoice) error
	Delete(id uint) error
	List(page, pageSize int) ([]model.Invoice, int64, error)
	Search(req *model.InvoiceSearchRequest) ([]model.InvoiceResponse, int64, error)
	GetByQuoteID(quoteID uint, page, pageSize int) ([]model.Invoice, int64, error)
	GetStats() (*model.InvoiceStats, error)
	UpdateStatus(id uint, status string) error
	UpdatePaidAmount(id uint, paidAmount float64) error
	GetOverdueInvoices() ([]model.Invoice, error)
	UpdateOverdueStatus() error
}

// invoiceRepository 发票仓储实现
type invoiceRepository struct {
	db *gorm.DB
}

// NewInvoiceRepository 创建发票仓储实例
func NewInvoiceRepository(db *gorm.DB) InvoiceRepository {
	return &invoiceRepository{db: db}
}

// Create 创建发票
func (r *invoiceRepository) Create(invoice *model.Invoice) error {
	// 如果没有设置开具日期，使用当前时间
	if invoice.IssuedDate.IsZero() {
		invoice.IssuedDate = time.Now()
	}
	
	return r.db.Create(invoice).Error
}

// GetByID 根据ID获取发票
func (r *invoiceRepository) GetByID(id uint) (*model.Invoice, error) {
	var invoice model.Invoice
	err := r.db.Preload("Quote").Preload("Quote.Project").Preload("Quote.Project.Customer").
		Preload("Incomes").First(&invoice, id).Error
	if err != nil {
		return nil, err
	}
	return &invoice, nil
}

// GetByInvoiceNumber 根据发票编号获取发票
func (r *invoiceRepository) GetByInvoiceNumber(invoiceNumber string) (*model.Invoice, error) {
	var invoice model.Invoice
	err := r.db.Preload("Quote").Preload("Quote.Project").Preload("Quote.Project.Customer").
		Preload("Incomes").Where("invoice_number = ?", invoiceNumber).First(&invoice).Error
	if err != nil {
		return nil, err
	}
	return &invoice, nil
}

// Update 更新发票
func (r *invoiceRepository) Update(invoice *model.Invoice) error {
	return r.db.Save(invoice).Error
}

// Delete 删除发票
func (r *invoiceRepository) Delete(id uint) error {
	return r.db.Delete(&model.Invoice{}, id).Error
}

// List 获取发票列表
func (r *invoiceRepository) List(page, pageSize int) ([]model.Invoice, int64, error) {
	var invoices []model.Invoice
	var total int64

	// 计算总数
	if err := r.db.Model(&model.Invoice{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err := r.db.Preload("Quote").Preload("Quote.Project").Preload("Quote.Project.Customer").
		Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&invoices).Error

	return invoices, total, err
}

// Search 搜索发票
func (r *invoiceRepository) Search(req *model.InvoiceSearchRequest) ([]model.InvoiceResponse, int64, error) {
	var invoices []model.InvoiceResponse
	var total int64

	query := r.db.Table("invoices i").
		Select("i.*, q.quote_number, p.name as project_name, c.name as customer_name").
		Joins("LEFT JOIN quotes q ON i.quote_id = q.id").
		Joins("LEFT JOIN projects p ON q.project_id = p.id").
		Joins("LEFT JOIN customers c ON p.customer_id = c.id")

	// 添加搜索条件
	if req.QuoteID != nil {
		query = query.Where("i.quote_id = ?", *req.QuoteID)
	}
	if req.Status != "" {
		query = query.Where("i.status = ?", req.Status)
	}
	if req.IssuedFrom != nil {
		query = query.Where("i.issued_date >= ?", *req.IssuedFrom)
	}
	if req.IssuedTo != nil {
		query = query.Where("i.issued_date <= ?", *req.IssuedTo)
	}
	if req.DueFrom != nil {
		query = query.Where("i.due_date >= ?", *req.DueFrom)
	}
	if req.DueTo != nil {
		query = query.Where("i.due_date <= ?", *req.DueTo)
	}
	if req.InvoiceNumber != "" {
		query = query.Where("i.invoice_number ILIKE ?", "%"+req.InvoiceNumber+"%")
	}

	// 计算总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	err := query.Order("i.created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&invoices).Error

	// 计算剩余金额和逾期状态
	for i := range invoices {
		invoices[i].RemainingAmount = invoices[i].Amount - invoices[i].PaidAmount
		if invoices[i].DueDate != nil {
			invoices[i].IsOverdue = time.Now().After(*invoices[i].DueDate) && invoices[i].Status != model.InvoiceStatusPaid
		}
	}

	return invoices, total, err
}

// GetByQuoteID 根据报价ID获取发票列表
func (r *invoiceRepository) GetByQuoteID(quoteID uint, page, pageSize int) ([]model.Invoice, int64, error) {
	var invoices []model.Invoice
	var total int64

	// 计算总数
	if err := r.db.Model(&model.Invoice{}).Where("quote_id = ?", quoteID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err := r.db.Preload("Quote").Preload("Incomes").
		Where("quote_id = ?", quoteID).
		Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&invoices).Error

	return invoices, total, err
}

// GetStats 获取发票统计
func (r *invoiceRepository) GetStats() (*model.InvoiceStats, error) {
	var stats model.InvoiceStats

	// 总发票数
	if err := r.db.Model(&model.Invoice{}).Count(&stats.TotalInvoices).Error; err != nil {
		return nil, err
	}

	// 各状态发票数
	statusCounts := []struct {
		Status string
		Count  int64
	}{}
	
	if err := r.db.Model(&model.Invoice{}).
		Select("status, COUNT(*) as count").
		Group("status").
		Find(&statusCounts).Error; err != nil {
		return nil, err
	}

	for _, sc := range statusCounts {
		switch sc.Status {
		case model.InvoiceStatusUnpaid:
			stats.UnpaidInvoices = sc.Count
		case model.InvoiceStatusPartiallyPaid:
			stats.PartiallyPaidInvoices = sc.Count
		case model.InvoiceStatusPaid:
			stats.PaidInvoices = sc.Count
		case model.InvoiceStatusOverdue:
			stats.OverdueInvoices = sc.Count
		}
	}

	// 金额统计
	var totalAmount, paidAmount, unpaidAmount, overdueAmount sql.NullFloat64
	
	// 总金额
	if err := r.db.Model(&model.Invoice{}).
		Select("SUM(amount) as total_amount").
		Row().Scan(&totalAmount); err != nil {
		return nil, err
	}
	
	// 已支付金额
	if err := r.db.Model(&model.Invoice{}).
		Select("SUM(paid_amount) as paid_amount").
		Row().Scan(&paidAmount); err != nil {
		return nil, err
	}
	
	// 未支付金额
	if err := r.db.Model(&model.Invoice{}).
		Select("SUM(amount - paid_amount) as unpaid_amount").
		Where("status != ?", model.InvoiceStatusPaid).
		Row().Scan(&unpaidAmount); err != nil {
		return nil, err
	}
	
	// 逾期金额
	if err := r.db.Model(&model.Invoice{}).
		Select("SUM(amount - paid_amount) as overdue_amount").
		Where("status = ?", model.InvoiceStatusOverdue).
		Row().Scan(&overdueAmount); err != nil {
		return nil, err
	}

	stats.TotalAmount = totalAmount.Float64
	stats.PaidAmount = paidAmount.Float64
	stats.UnpaidAmount = unpaidAmount.Float64
	stats.OverdueAmount = overdueAmount.Float64

	return &stats, nil
}

// UpdateStatus 更新发票状态
func (r *invoiceRepository) UpdateStatus(id uint, status string) error {
	return r.db.Model(&model.Invoice{}).Where("id = ?", id).Update("status", status).Error
}

// UpdatePaidAmount 更新已支付金额
func (r *invoiceRepository) UpdatePaidAmount(id uint, paidAmount float64) error {
	return r.db.Model(&model.Invoice{}).Where("id = ?", id).Update("paid_amount", paidAmount).Error
}

// GetOverdueInvoices 获取逾期发票
func (r *invoiceRepository) GetOverdueInvoices() ([]model.Invoice, error) {
	var invoices []model.Invoice
	now := time.Now()
	
	err := r.db.Where("due_date < ? AND status != ?", now, model.InvoiceStatusPaid).
		Find(&invoices).Error
	
	return invoices, err
}

// UpdateOverdueStatus 更新逾期状态
func (r *invoiceRepository) UpdateOverdueStatus() error {
	now := time.Now()
	
	return r.db.Model(&model.Invoice{}).
		Where("due_date < ? AND status NOT IN (?)", now, []string{model.InvoiceStatusPaid, model.InvoiceStatusOverdue}).
		Update("status", model.InvoiceStatusOverdue).Error
}