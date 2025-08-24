package service

import (
	"backend-app/internal/model"
	"backend-app/internal/repository"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// ExpenseService 支出服务接口
type ExpenseService interface {
	CreateExpense(req *model.CreateExpenseRequest) (*model.Expense, error)
	GetExpense(id uint) (*model.Expense, error)
	UpdateExpense(id uint, req *model.UpdateExpenseRequest) (*model.Expense, error)
	DeleteExpense(id uint) error
	ListExpenses(page, pageSize int) (*model.ExpenseListResponse, error)
	SearchExpenses(req *model.ExpenseSearchRequest) (*model.ExpenseListResponse, error)
	GetExpensesByProject(projectID uint, page, pageSize int) (*model.ExpenseListResponse, error)
	GetExpenseStats() (*model.ExpenseStats, error)
	GetMonthlyStats(year int) ([]model.MonthlyExpenseStats, error)
	GetCategoryStats() (map[string]model.CategoryStats, error)
	GetSupplierStats(limit int) ([]model.SupplierStats, error)
	GetProjectExpenseStats(limit int) ([]model.ProjectExpenseStats, error)
}

// expenseService 支出服务实现
type expenseService struct {
	expenseRepo repository.ExpenseRepository
	projectRepo repository.ProjectRepository
}

// NewExpenseService 创建支出服务实例
func NewExpenseService(expenseRepo repository.ExpenseRepository, projectRepo repository.ProjectRepository) ExpenseService {
	return &expenseService{
		expenseRepo: expenseRepo,
		projectRepo: projectRepo,
	}
}

// CreateExpense 创建支出记录
func (s *expenseService) CreateExpense(req *model.CreateExpenseRequest) (*model.Expense, error) {
	// 验证项目是否存在
	_, err := s.projectRepo.GetByID(int(req.ProjectID))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("项目不存在")
		}
		return nil, fmt.Errorf("验证项目失败: %w", err)
	}

	// 验证类别
	if req.Category != "" && !isValidExpenseCategory(req.Category) {
		return nil, errors.New("无效的支出类别")
	}

	expense := &model.Expense{
		ProjectID:   req.ProjectID,
		Category:    req.Category,
		Amount:      req.Amount,
		Supplier:    req.Supplier,
		Description: req.Description,
	}

	// 设置支出日期
	if req.Date != nil {
		expense.Date = *req.Date
	} else {
		expense.Date = time.Now()
	}

	// 创建支出记录
	if err := s.expenseRepo.Create(expense); err != nil {
		return nil, fmt.Errorf("创建支出记录失败: %w", err)
	}

	// 重新获取完整信息
	return s.expenseRepo.GetByID(expense.ID)
}

// GetExpense 获取支出记录详情
func (s *expenseService) GetExpense(id uint) (*model.Expense, error) {
	expense, err := s.expenseRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("支出记录不存在")
		}
		return nil, fmt.Errorf("获取支出记录失败: %w", err)
	}
	return expense, nil
}

// UpdateExpense 更新支出记录
func (s *expenseService) UpdateExpense(id uint, req *model.UpdateExpenseRequest) (*model.Expense, error) {
	expense, err := s.expenseRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("支出记录不存在")
		}
		return nil, fmt.Errorf("获取支出记录失败: %w", err)
	}

	// 更新字段
	if req.Category != "" {
		if !isValidExpenseCategory(req.Category) {
			return nil, errors.New("无效的支出类别")
		}
		expense.Category = req.Category
	}

	if req.Amount != nil {
		expense.Amount = *req.Amount
	}

	if req.Date != nil {
		expense.Date = *req.Date
	}

	if req.Supplier != "" {
		expense.Supplier = req.Supplier
	}

	if req.Description != "" {
		expense.Description = req.Description
	}

	// 保存更新
	if err := s.expenseRepo.Update(expense); err != nil {
		return nil, fmt.Errorf("更新支出记录失败: %w", err)
	}

	return s.expenseRepo.GetByID(id)
}

// DeleteExpense 删除支出记录
func (s *expenseService) DeleteExpense(id uint) error {
	// 检查支出记录是否存在
	if _, err := s.expenseRepo.GetByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("支出记录不存在")
		}
		return fmt.Errorf("获取支出记录失败: %w", err)
	}

	if err := s.expenseRepo.Delete(id); err != nil {
		return fmt.Errorf("删除支出记录失败: %w", err)
	}

	return nil
}

// ListExpenses 获取支出记录列表
func (s *expenseService) ListExpenses(page, pageSize int) (*model.ExpenseListResponse, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	expenses, total, err := s.expenseRepo.List(page, pageSize)
	if err != nil {
		return nil, fmt.Errorf("获取支出记录列表失败: %w", err)
	}

	// 转换为响应格式
	expenseResponses := make([]model.ExpenseResponse, len(expenses))
	for i, expense := range expenses {
		expenseResponses[i] = model.ExpenseResponse{
			Expense: &expense,
		}
		if expense.Project != nil {
			expenseResponses[i].ProjectName = expense.Project.Name
			if expense.Project.Customer.ID != 0 {
				expenseResponses[i].CustomerName = expense.Project.Customer.Name
			}
		}
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))

	return &model.ExpenseListResponse{
		Expenses:   expenseResponses,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// SearchExpenses 搜索支出记录
func (s *expenseService) SearchExpenses(req *model.ExpenseSearchRequest) (*model.ExpenseListResponse, error) {
	expenses, total, err := s.expenseRepo.Search(req)
	if err != nil {
		return nil, fmt.Errorf("搜索支出记录失败: %w", err)
	}

	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))

	return &model.ExpenseListResponse{
		Expenses:   expenses,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// GetExpensesByProject 获取项目的支出记录列表
func (s *expenseService) GetExpensesByProject(projectID uint, page, pageSize int) (*model.ExpenseListResponse, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	// 验证项目是否存在
	if _, err := s.projectRepo.GetByID(int(projectID)); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("项目不存在")
		}
		return nil, fmt.Errorf("验证项目失败: %w", err)
	}

	expenses, total, err := s.expenseRepo.GetByProjectID(projectID, page, pageSize)
	if err != nil {
		return nil, fmt.Errorf("获取项目支出记录列表失败: %w", err)
	}

	// 转换为响应格式
	expenseResponses := make([]model.ExpenseResponse, len(expenses))
	for i, expense := range expenses {
		expenseResponses[i] = model.ExpenseResponse{
			Expense: &expense,
		}
		if expense.Project != nil {
			expenseResponses[i].ProjectName = expense.Project.Name
		}
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))

	return &model.ExpenseListResponse{
		Expenses:   expenseResponses,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// GetExpenseStats 获取支出统计
func (s *expenseService) GetExpenseStats() (*model.ExpenseStats, error) {
	stats, err := s.expenseRepo.GetStats()
	if err != nil {
		return nil, fmt.Errorf("获取支出统计失败: %w", err)
	}
	return stats, nil
}

// GetMonthlyStats 获取月度统计
func (s *expenseService) GetMonthlyStats(year int) ([]model.MonthlyExpenseStats, error) {
	stats, err := s.expenseRepo.GetMonthlyStats(year)
	if err != nil {
		return nil, fmt.Errorf("获取月度统计失败: %w", err)
	}
	return stats, nil
}

// GetCategoryStats 获取类别统计
func (s *expenseService) GetCategoryStats() (map[string]model.CategoryStats, error) {
	stats, err := s.expenseRepo.GetCategoryStats()
	if err != nil {
		return nil, fmt.Errorf("获取类别统计失败: %w", err)
	}
	return stats, nil
}

// GetSupplierStats 获取供应商统计
func (s *expenseService) GetSupplierStats(limit int) ([]model.SupplierStats, error) {
	if limit <= 0 {
		limit = 10
	}
	
	stats, err := s.expenseRepo.GetSupplierStats(limit)
	if err != nil {
		return nil, fmt.Errorf("获取供应商统计失败: %w", err)
	}
	return stats, nil
}

// GetProjectExpenseStats 获取项目支出统计
func (s *expenseService) GetProjectExpenseStats(limit int) ([]model.ProjectExpenseStats, error) {
	if limit <= 0 {
		limit = 10
	}
	
	stats, err := s.expenseRepo.GetProjectExpenseStats(limit)
	if err != nil {
		return nil, fmt.Errorf("获取项目支出统计失败: %w", err)
	}
	return stats, nil
}

// isValidExpenseCategory 验证支出类别是否有效
func isValidExpenseCategory(category string) bool {
	validCategories := []string{
		model.ExpenseCategoryMaterial,
		model.ExpenseCategoryTool,
		model.ExpenseCategoryOther,
	}
	
	for _, validCategory := range validCategories {
		if category == validCategory {
			return true
		}
	}
	return false
}