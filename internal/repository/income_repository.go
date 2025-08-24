package repository

import (
	"backend-app/internal/model"
	"database/sql"
	"time"

	"gorm.io/gorm"
)

// IncomeRepository 收入仓储接口
type IncomeRepository interface {
	Create(income *model.Income) error
	GetByID(id uint) (*model.Income, error)
	Update(income *model.Income) error
	Delete(id uint) error
	List(page, pageSize int) ([]model.Income, int64, error)
	Search(req *model.IncomeSearchRequest) ([]model.IncomeResponse, int64, error)
	GetByInvoiceID(invoiceID uint, page, pageSize int) ([]model.Income, int64, error)
	GetStats() (*model.IncomeStats, error)
	GetTotalByInvoiceID(invoiceID uint) (float64, error)
	GetMonthlyStats(year int) ([]model.MonthlyIncomeStats, error)
}

// incomeRepository 收入仓储实现
type incomeRepository struct {
	db *gorm.DB
}

// NewIncomeRepository 创建收入仓储实例
func NewIncomeRepository(db *gorm.DB) IncomeRepository {
	return &incomeRepository{db: db}
}

// Create 创建收入记录
func (r *incomeRepository) Create(income *model.Income) error {
	// 如果没有设置日期，使用当前时间
	if income.Date.IsZero() {
		income.Date = time.Now()
	}
	
	return r.db.Create(income).Error
}

// GetByID 根据ID获取收入记录
func (r *incomeRepository) GetByID(id uint) (*model.Income, error) {
	var income model.Income
	err := r.db.Preload("Invoice").Preload("Invoice.Quote").
		Preload("Invoice.Quote.Project").Preload("Invoice.Quote.Project.Customer").
		First(&income, id).Error
	if err != nil {
		return nil, err
	}
	return &income, nil
}

// Update 更新收入记录
func (r *incomeRepository) Update(income *model.Income) error {
	return r.db.Save(income).Error
}

// Delete 删除收入记录
func (r *incomeRepository) Delete(id uint) error {
	return r.db.Delete(&model.Income{}, id).Error
}

// List 获取收入记录列表
func (r *incomeRepository) List(page, pageSize int) ([]model.Income, int64, error) {
	var incomes []model.Income
	var total int64

	// 计算总数
	if err := r.db.Model(&model.Income{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err := r.db.Preload("Invoice").Preload("Invoice.Quote").
		Preload("Invoice.Quote.Project").Preload("Invoice.Quote.Project.Customer").
		Order("date DESC").
		Offset(offset).Limit(pageSize).
		Find(&incomes).Error

	return incomes, total, err
}

// Search 搜索收入记录
func (r *incomeRepository) Search(req *model.IncomeSearchRequest) ([]model.IncomeResponse, int64, error) {
	var incomes []model.IncomeResponse
	var total int64

	query := r.db.Table("incomes inc").
		Select("inc.*, i.invoice_number, q.quote_number, p.name as project_name, c.name as customer_name").
		Joins("LEFT JOIN invoices i ON inc.invoice_id = i.id").
		Joins("LEFT JOIN quotes q ON i.quote_id = q.id").
		Joins("LEFT JOIN projects p ON q.project_id = p.id").
		Joins("LEFT JOIN customers c ON p.customer_id = c.id")

	// 添加搜索条件
	if req.InvoiceID != nil {
		query = query.Where("inc.invoice_id = ?", *req.InvoiceID)
	}
	if req.PaymentMethod != "" {
		query = query.Where("inc.payment_method = ?", req.PaymentMethod)
	}
	if req.DateFrom != nil {
		query = query.Where("inc.date >= ?", *req.DateFrom)
	}
	if req.DateTo != nil {
		query = query.Where("inc.date <= ?", *req.DateTo)
	}
	if req.AmountMin != nil {
		query = query.Where("inc.amount >= ?", *req.AmountMin)
	}
	if req.AmountMax != nil {
		query = query.Where("inc.amount <= ?", *req.AmountMax)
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
	err := query.Order("inc.date DESC").
		Offset(offset).Limit(pageSize).
		Find(&incomes).Error

	return incomes, total, err
}

// GetByInvoiceID 根据发票ID获取收入记录列表
func (r *incomeRepository) GetByInvoiceID(invoiceID uint, page, pageSize int) ([]model.Income, int64, error) {
	var incomes []model.Income
	var total int64

	// 计算总数
	if err := r.db.Model(&model.Income{}).Where("invoice_id = ?", invoiceID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err := r.db.Preload("Invoice").
		Where("invoice_id = ?", invoiceID).
		Order("date DESC").
		Offset(offset).Limit(pageSize).
		Find(&incomes).Error

	return incomes, total, err
}

// GetStats 获取收入统计
func (r *incomeRepository) GetStats() (*model.IncomeStats, error) {
	var stats model.IncomeStats

	// 总收入记录数
	if err := r.db.Model(&model.Income{}).Count(&stats.TotalIncomes).Error; err != nil {
		return nil, err
	}

	// 总金额和平均金额
	var totalAmount sql.NullFloat64
	if err := r.db.Model(&model.Income{}).
		Select("SUM(amount) as total_amount").
		Row().Scan(&totalAmount); err != nil {
		return nil, err
	}
	stats.TotalAmount = totalAmount.Float64

	if stats.TotalIncomes > 0 {
		stats.AverageAmount = stats.TotalAmount / float64(stats.TotalIncomes)
	}

	// 本月统计
	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	monthEnd := monthStart.AddDate(0, 1, 0).Add(-time.Second)

	if err := r.db.Model(&model.Income{}).
		Where("date BETWEEN ? AND ?", monthStart, monthEnd).
		Count(&stats.IncomesThisMonth).Error; err != nil {
		return nil, err
	}

	var amountThisMonth sql.NullFloat64
	if err := r.db.Model(&model.Income{}).
		Select("SUM(amount) as amount_this_month").
		Where("date BETWEEN ? AND ?", monthStart, monthEnd).
		Row().Scan(&amountThisMonth); err != nil {
		return nil, err
	}
	stats.AmountThisMonth = amountThisMonth.Float64

	// 支付方式统计
	paymentStats := []struct {
		PaymentMethod string
		Count         int64
		Amount        float64
	}{}

	if err := r.db.Model(&model.Income{}).
		Select("payment_method, COUNT(*) as count, SUM(amount) as amount").
		Group("payment_method").
		Find(&paymentStats).Error; err != nil {
		return nil, err
	}

	stats.PaymentMethodStats = make(map[string]model.PaymentStats)
	for _, ps := range paymentStats {
		stats.PaymentMethodStats[ps.PaymentMethod] = model.PaymentStats{
			Count:  ps.Count,
			Amount: ps.Amount,
		}
	}

	// 月度统计（最近12个月）
	monthlyStats, err := r.GetMonthlyStats(now.Year())
	if err != nil {
		return nil, err
	}
	stats.MonthlyStats = monthlyStats

	return &stats, nil
}

// GetTotalByInvoiceID 获取发票的总支付金额
func (r *incomeRepository) GetTotalByInvoiceID(invoiceID uint) (float64, error) {
	var total sql.NullFloat64
	err := r.db.Model(&model.Income{}).
		Select("SUM(amount) as total").
		Where("invoice_id = ?", invoiceID).
		Row().Scan(&total)
	
	return total.Float64, err
}

// GetMonthlyStats 获取指定年份的月度统计
func (r *incomeRepository) GetMonthlyStats(year int) ([]model.MonthlyIncomeStats, error) {
	var stats []model.MonthlyIncomeStats

	// 获取最近12个月的数据
	now := time.Now()
	startDate := now.AddDate(-1, 0, 0) // 一年前

	monthlyData := []struct {
		Year   int
		Month  int
		Count  int64
		Amount float64
	}{}

	err := r.db.Model(&model.Income{}).
		Select("EXTRACT(year FROM date) as year, EXTRACT(month FROM date) as month, COUNT(*) as count, SUM(amount) as amount").
		Where("date >= ?", startDate).
		Group("EXTRACT(year FROM date), EXTRACT(month FROM date)").
		Order("year, month").
		Find(&monthlyData).Error

	if err != nil {
		return nil, err
	}

	for _, data := range monthlyData {
		stats = append(stats, model.MonthlyIncomeStats{
			Year:   data.Year,
			Month:  data.Month,
			Count:  data.Count,
			Amount: data.Amount,
		})
	}

	return stats, nil
}