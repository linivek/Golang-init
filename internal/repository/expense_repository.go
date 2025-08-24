package repository

import (
	"backend-app/internal/model"
	"database/sql"
	"time"

	"gorm.io/gorm"
)

// ExpenseRepository 支出仓储接口
type ExpenseRepository interface {
	Create(expense *model.Expense) error
	GetByID(id uint) (*model.Expense, error)
	Update(expense *model.Expense) error
	Delete(id uint) error
	List(page, pageSize int) ([]model.Expense, int64, error)
	Search(req *model.ExpenseSearchRequest) ([]model.ExpenseResponse, int64, error)
	GetByProjectID(projectID uint, page, pageSize int) ([]model.Expense, int64, error)
	GetStats() (*model.ExpenseStats, error)
	GetTotalByProjectID(projectID uint) (float64, error)
	GetMonthlyStats(year int) ([]model.MonthlyExpenseStats, error)
	GetCategoryStats() (map[string]model.CategoryStats, error)
	GetSupplierStats(limit int) ([]model.SupplierStats, error)
	GetProjectExpenseStats(limit int) ([]model.ProjectExpenseStats, error)
}

// expenseRepository 支出仓储实现
type expenseRepository struct {
	db *gorm.DB
}

// NewExpenseRepository 创建支出仓储实例
func NewExpenseRepository(db *gorm.DB) ExpenseRepository {
	return &expenseRepository{db: db}
}

// Create 创建支出记录
func (r *expenseRepository) Create(expense *model.Expense) error {
	// 如果没有设置日期，使用当前时间
	if expense.Date.IsZero() {
		expense.Date = time.Now()
	}
	
	return r.db.Create(expense).Error
}

// GetByID 根据ID获取支出记录
func (r *expenseRepository) GetByID(id uint) (*model.Expense, error) {
	var expense model.Expense
	err := r.db.Preload("Project").Preload("Project.Customer").First(&expense, id).Error
	if err != nil {
		return nil, err
	}
	return &expense, nil
}

// Update 更新支出记录
func (r *expenseRepository) Update(expense *model.Expense) error {
	return r.db.Save(expense).Error
}

// Delete 删除支出记录
func (r *expenseRepository) Delete(id uint) error {
	return r.db.Delete(&model.Expense{}, id).Error
}

// List 获取支出记录列表
func (r *expenseRepository) List(page, pageSize int) ([]model.Expense, int64, error) {
	var expenses []model.Expense
	var total int64

	// 计算总数
	if err := r.db.Model(&model.Expense{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err := r.db.Preload("Project").Preload("Project.Customer").
		Order("date DESC").
		Offset(offset).Limit(pageSize).
		Find(&expenses).Error

	return expenses, total, err
}

// Search 搜索支出记录
func (r *expenseRepository) Search(req *model.ExpenseSearchRequest) ([]model.ExpenseResponse, int64, error) {
	var expenses []model.ExpenseResponse
	var total int64

	query := r.db.Table("expenses e").
		Select("e.*, p.name as project_name, c.name as customer_name").
		Joins("LEFT JOIN projects p ON e.project_id = p.id").
		Joins("LEFT JOIN customers c ON p.customer_id = c.id")

	// 添加搜索条件
	if req.ProjectID != nil {
		query = query.Where("e.project_id = ?", *req.ProjectID)
	}
	if req.Category != "" {
		query = query.Where("e.category = ?", req.Category)
	}
	if req.Supplier != "" {
		query = query.Where("e.supplier ILIKE ?", "%"+req.Supplier+"%")
	}
	if req.DateFrom != nil {
		query = query.Where("e.date >= ?", *req.DateFrom)
	}
	if req.DateTo != nil {
		query = query.Where("e.date <= ?", *req.DateTo)
	}
	if req.AmountMin != nil {
		query = query.Where("e.amount >= ?", *req.AmountMin)
	}
	if req.AmountMax != nil {
		query = query.Where("e.amount <= ?", *req.AmountMax)
	}
	if req.Description != "" {
		query = query.Where("e.description ILIKE ?", "%"+req.Description+"%")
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
	err := query.Order("e.date DESC").
		Offset(offset).Limit(pageSize).
		Find(&expenses).Error

	return expenses, total, err
}

// GetByProjectID 根据项目ID获取支出记录列表
func (r *expenseRepository) GetByProjectID(projectID uint, page, pageSize int) ([]model.Expense, int64, error) {
	var expenses []model.Expense
	var total int64

	// 计算总数
	if err := r.db.Model(&model.Expense{}).Where("project_id = ?", projectID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err := r.db.Preload("Project").
		Where("project_id = ?", projectID).
		Order("date DESC").
		Offset(offset).Limit(pageSize).
		Find(&expenses).Error

	return expenses, total, err
}

// GetStats 获取支出统计
func (r *expenseRepository) GetStats() (*model.ExpenseStats, error) {
	var stats model.ExpenseStats

	// 总支出记录数
	if err := r.db.Model(&model.Expense{}).Count(&stats.TotalExpenses).Error; err != nil {
		return nil, err
	}

	// 总金额和平均金额
	var totalAmount sql.NullFloat64
	if err := r.db.Model(&model.Expense{}).
		Select("SUM(amount) as total_amount").
		Row().Scan(&totalAmount); err != nil {
		return nil, err
	}
	stats.TotalAmount = totalAmount.Float64

	if stats.TotalExpenses > 0 {
		stats.AverageAmount = stats.TotalAmount / float64(stats.TotalExpenses)
	}

	// 本月统计
	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	monthEnd := monthStart.AddDate(0, 1, 0).Add(-time.Second)

	if err := r.db.Model(&model.Expense{}).
		Where("date BETWEEN ? AND ?", monthStart, monthEnd).
		Count(&stats.ExpensesThisMonth).Error; err != nil {
		return nil, err
	}

	var amountThisMonth sql.NullFloat64
	if err := r.db.Model(&model.Expense{}).
		Select("SUM(amount) as amount_this_month").
		Where("date BETWEEN ? AND ?", monthStart, monthEnd).
		Row().Scan(&amountThisMonth); err != nil {
		return nil, err
	}
	stats.AmountThisMonth = amountThisMonth.Float64

	// 类别统计
	categoryStats, err := r.GetCategoryStats()
	if err != nil {
		return nil, err
	}
	stats.CategoryStats = categoryStats

	// 供应商统计（前10名）
	supplierStats, err := r.GetSupplierStats(10)
	if err != nil {
		return nil, err
	}
	stats.SupplierStats = supplierStats

	// 月度统计（最近12个月）
	monthlyStats, err := r.GetMonthlyStats(now.Year())
	if err != nil {
		return nil, err
	}
	stats.MonthlyStats = monthlyStats

	// 项目支出统计（前10名）
	projectStats, err := r.GetProjectExpenseStats(10)
	if err != nil {
		return nil, err
	}
	stats.ProjectExpenseStats = projectStats

	return &stats, nil
}

// GetTotalByProjectID 获取项目的总支出金额
func (r *expenseRepository) GetTotalByProjectID(projectID uint) (float64, error) {
	var total sql.NullFloat64
	err := r.db.Model(&model.Expense{}).
		Select("SUM(amount) as total").
		Where("project_id = ?", projectID).
		Row().Scan(&total)
	
	return total.Float64, err
}

// GetMonthlyStats 获取指定年份的月度统计
func (r *expenseRepository) GetMonthlyStats(year int) ([]model.MonthlyExpenseStats, error) {
	var stats []model.MonthlyExpenseStats

	// 获取最近12个月的数据
	now := time.Now()
	startDate := now.AddDate(-1, 0, 0) // 一年前

	monthlyData := []struct {
		Year   int
		Month  int
		Count  int64
		Amount float64
	}{}

	err := r.db.Model(&model.Expense{}).
		Select("EXTRACT(year FROM date) as year, EXTRACT(month FROM date) as month, COUNT(*) as count, SUM(amount) as amount").
		Where("date >= ?", startDate).
		Group("EXTRACT(year FROM date), EXTRACT(month FROM date)").
		Order("year, month").
		Find(&monthlyData).Error

	if err != nil {
		return nil, err
	}

	for _, data := range monthlyData {
		stats = append(stats, model.MonthlyExpenseStats{
			Year:   data.Year,
			Month:  data.Month,
			Count:  data.Count,
			Amount: data.Amount,
		})
	}

	return stats, nil
}

// GetCategoryStats 获取类别统计
func (r *expenseRepository) GetCategoryStats() (map[string]model.CategoryStats, error) {
	categoryData := []struct {
		Category string
		Count    int64
		Amount   float64
	}{}

	err := r.db.Model(&model.Expense{}).
		Select("category, COUNT(*) as count, SUM(amount) as amount").
		Group("category").
		Find(&categoryData).Error

	if err != nil {
		return nil, err
	}

	stats := make(map[string]model.CategoryStats)
	for _, data := range categoryData {
		stats[data.Category] = model.CategoryStats{
			Count:  data.Count,
			Amount: data.Amount,
		}
	}

	return stats, nil
}

// GetSupplierStats 获取供应商统计
func (r *expenseRepository) GetSupplierStats(limit int) ([]model.SupplierStats, error) {
	var stats []model.SupplierStats

	err := r.db.Model(&model.Expense{}).
		Select("supplier, COUNT(*) as count, SUM(amount) as amount").
		Where("supplier != ''").
		Group("supplier").
		Order("amount DESC").
		Limit(limit).
		Find(&stats).Error

	return stats, err
}

// GetProjectExpenseStats 获取项目支出统计
func (r *expenseRepository) GetProjectExpenseStats(limit int) ([]model.ProjectExpenseStats, error) {
	var stats []model.ProjectExpenseStats

	err := r.db.Table("expenses e").
		Select("e.project_id, p.name as project_name, c.name as customer_name, COUNT(*) as count, SUM(e.amount) as amount").
		Joins("LEFT JOIN projects p ON e.project_id = p.id").
		Joins("LEFT JOIN customers c ON p.customer_id = c.id").
		Group("e.project_id, p.name, c.name").
		Order("amount DESC").
		Limit(limit).
		Find(&stats).Error

	return stats, err
}