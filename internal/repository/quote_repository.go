package repository

import (
	"backend-app/internal/model"
	"database/sql"
	"time"

	"gorm.io/gorm"
)

// QuoteRepository 报价仓储接口
type QuoteRepository interface {
	Create(quote *model.Quote) error
	GetByID(id uint) (*model.Quote, error)
	GetByQuoteNumber(quoteNumber string) (*model.Quote, error)
	Update(quote *model.Quote) error
	Delete(id uint) error
	List(page, pageSize int) ([]model.Quote, int64, error)
	Search(req *model.QuoteSearchRequest) ([]model.QuoteResponse, int64, error)
	GetByProjectID(projectID uint, page, pageSize int) ([]model.Quote, int64, error)
	GetStats() (*model.QuoteStats, error)
	UpdateStatus(id uint, status string) error
	CalculateTotals(id uint) error
}

// quoteRepository 报价仓储实现
type quoteRepository struct {
	db *gorm.DB
}

// NewQuoteRepository 创建报价仓储实例
func NewQuoteRepository(db *gorm.DB) QuoteRepository {
	return &quoteRepository{db: db}
}

// Create 创建报价
func (r *quoteRepository) Create(quote *model.Quote) error {
	// 如果没有设置日期，使用当前时间
	if quote.Date.IsZero() {
		quote.Date = time.Now()
	}
	
	return r.db.Create(quote).Error
}

// GetByID 根据ID获取报价
func (r *quoteRepository) GetByID(id uint) (*model.Quote, error) {
	var quote model.Quote
	err := r.db.Preload("Project").Preload("Project.Customer").First(&quote, id).Error
	if err != nil {
		return nil, err
	}
	return &quote, nil
}

// GetByQuoteNumber 根据报价编号获取报价
func (r *quoteRepository) GetByQuoteNumber(quoteNumber string) (*model.Quote, error) {
	var quote model.Quote
	err := r.db.Preload("Project").Preload("Project.Customer").Where("quote_number = ?", quoteNumber).First(&quote).Error
	if err != nil {
		return nil, err
	}
	return &quote, nil
}

// Update 更新报价
func (r *quoteRepository) Update(quote *model.Quote) error {
	return r.db.Save(quote).Error
}

// Delete 删除报价
func (r *quoteRepository) Delete(id uint) error {
	return r.db.Delete(&model.Quote{}, id).Error
}

// List 获取报价列表
func (r *quoteRepository) List(page, pageSize int) ([]model.Quote, int64, error) {
	var quotes []model.Quote
	var total int64

	// 计算总数
	if err := r.db.Model(&model.Quote{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err := r.db.Preload("Project").Preload("Project.Customer").
		Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&quotes).Error

	return quotes, total, err
}

// Search 搜索报价
func (r *quoteRepository) Search(req *model.QuoteSearchRequest) ([]model.QuoteResponse, int64, error) {
	var quotes []model.QuoteResponse
	var total int64

	query := r.db.Table("quotes q").
		Select("q.*, p.name as project_name, c.name as customer_name").
		Joins("LEFT JOIN projects p ON q.project_id = p.id").
		Joins("LEFT JOIN customers c ON p.customer_id = c.id")

	// 添加搜索条件
	if req.ProjectID != nil {
		query = query.Where("q.project_id = ?", *req.ProjectID)
	}
	if req.Status != "" {
		query = query.Where("q.status = ?", req.Status)
	}
	if req.DateFrom != nil {
		query = query.Where("q.date >= ?", *req.DateFrom)
	}
	if req.DateTo != nil {
		query = query.Where("q.date <= ?", *req.DateTo)
	}
	if req.QuoteNumber != "" {
		query = query.Where("q.quote_number ILIKE ?", "%"+req.QuoteNumber+"%")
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
	err := query.Order("q.created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&quotes).Error

	return quotes, total, err
}

// GetByProjectID 根据项目ID获取报价列表
func (r *quoteRepository) GetByProjectID(projectID uint, page, pageSize int) ([]model.Quote, int64, error) {
	var quotes []model.Quote
	var total int64

	// 计算总数
	if err := r.db.Model(&model.Quote{}).Where("project_id = ?", projectID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err := r.db.Preload("Project").
		Where("project_id = ?", projectID).
		Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&quotes).Error

	return quotes, total, err
}

// GetStats 获取报价统计
func (r *quoteRepository) GetStats() (*model.QuoteStats, error) {
	var stats model.QuoteStats

	// 总报价数
	if err := r.db.Model(&model.Quote{}).Count(&stats.TotalQuotes).Error; err != nil {
		return nil, err
	}

	// 各状态报价数
	statusCounts := []struct {
		Status string
		Count  int64
	}{}
	
	if err := r.db.Model(&model.Quote{}).
		Select("status, COUNT(*) as count").
		Group("status").
		Find(&statusCounts).Error; err != nil {
		return nil, err
	}

	for _, sc := range statusCounts {
		switch sc.Status {
		case model.QuoteStatusDraft:
			stats.DraftQuotes = sc.Count
		case model.QuoteStatusSent:
			stats.SentQuotes = sc.Count
		case model.QuoteStatusAccepted:
			stats.AcceptedQuotes = sc.Count
		case model.QuoteStatusRejected:
			stats.RejectedQuotes = sc.Count
		}
	}

	// 总价值和已接受价值
	var totalValue, acceptedValue sql.NullFloat64
	
	if err := r.db.Model(&model.Quote{}).
		Select("SUM(total) as total_value").
		Row().Scan(&totalValue); err != nil {
		return nil, err
	}
	
	if err := r.db.Model(&model.Quote{}).
		Select("SUM(total) as accepted_value").
		Where("status = ?", model.QuoteStatusAccepted).
		Row().Scan(&acceptedValue); err != nil {
		return nil, err
	}

	stats.TotalValue = totalValue.Float64
	stats.AcceptedValue = acceptedValue.Float64

	// 平均价值
	if stats.TotalQuotes > 0 {
		stats.AverageValue = stats.TotalValue / float64(stats.TotalQuotes)
	}

	return &stats, nil
}

// UpdateStatus 更新报价状态
func (r *quoteRepository) UpdateStatus(id uint, status string) error {
	return r.db.Model(&model.Quote{}).Where("id = ?", id).Update("status", status).Error
}

// CalculateTotals 计算报价总额（基于关联的LineItems）
func (r *quoteRepository) CalculateTotals(id uint) error {
	// 获取报价信息
	var quote model.Quote
	if err := r.db.First(&quote, id).Error; err != nil {
		return err
	}

	// 计算项目中所有LineItem的总额作为subtotal
	var subtotal float64
	err := r.db.Model(&model.LineItem{}).
		Where("project_id = ?", quote.ProjectID).
		Select("COALESCE(SUM(quantity * unit_price), 0)").
		Row().Scan(&subtotal)
	if err != nil {
		return err
	}

	// 计算GST (假设10%)
	gst := subtotal * 0.1
	total := subtotal + gst

	// 更新报价
	return r.db.Model(&quote).Updates(map[string]interface{}{
		"subtotal": subtotal,
		"gst":      gst,
		"total":    total,
	}).Error
}