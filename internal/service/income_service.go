package service

import (
	"backend-app/internal/model"
	"backend-app/internal/repository"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// IncomeService 收入服务接口
type IncomeService interface {
	CreateIncome(req *model.CreateIncomeRequest) (*model.Income, error)
	GetIncome(id uint) (*model.Income, error)
	UpdateIncome(id uint, req *model.UpdateIncomeRequest) (*model.Income, error)
	DeleteIncome(id uint) error
	ListIncomes(page, pageSize int) (*model.IncomeListResponse, error)
	SearchIncomes(req *model.IncomeSearchRequest) (*model.IncomeListResponse, error)
	GetIncomesByInvoice(invoiceID uint, page, pageSize int) (*model.IncomeListResponse, error)
	GetIncomeStats() (*model.IncomeStats, error)
	GetMonthlyStats(year int) ([]model.MonthlyIncomeStats, error)
}

// incomeService 收入服务实现
type incomeService struct {
	incomeRepo  repository.IncomeRepository
	invoiceRepo repository.InvoiceRepository
}

// NewIncomeService 创建收入服务实例
func NewIncomeService(incomeRepo repository.IncomeRepository, invoiceRepo repository.InvoiceRepository) IncomeService {
	return &incomeService{
		incomeRepo:  incomeRepo,
		invoiceRepo: invoiceRepo,
	}
}

// CreateIncome 创建收入记录
func (s *incomeService) CreateIncome(req *model.CreateIncomeRequest) (*model.Income, error) {
	// 验证发票是否存在
	invoice, err := s.invoiceRepo.GetByID(req.InvoiceID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("发票不存在")
		}
		return nil, fmt.Errorf("验证发票失败: %w", err)
	}

	// 检查支付金额是否超过剩余未支付金额
	remainingAmount := invoice.Amount - invoice.PaidAmount
	if req.Amount > remainingAmount {
		return nil, fmt.Errorf("支付金额不能超过剩余未支付金额 %.2f", remainingAmount)
	}

	// 验证支付方式
	if req.PaymentMethod != "" && !isValidPaymentMethod(req.PaymentMethod) {
		return nil, errors.New("无效的支付方式")
	}

	income := &model.Income{
		InvoiceID:     req.InvoiceID,
		Amount:        req.Amount,
		PaymentMethod: req.PaymentMethod,
		Notes:         req.Notes,
	}

	// 设置支付日期
	if req.Date != nil {
		income.Date = *req.Date
	} else {
		income.Date = time.Now()
	}

	// 创建收入记录
	if err := s.incomeRepo.Create(income); err != nil {
		return nil, fmt.Errorf("创建收入记录失败: %w", err)
	}

	// 更新发票的已支付金额和状态
	if err := s.updateInvoiceAfterPayment(req.InvoiceID); err != nil {
		// 记录错误但不影响收入记录的创建
		fmt.Printf("更新发票状态失败: %v\n", err)
	}

	// 重新获取完整信息
	return s.incomeRepo.GetByID(income.ID)
}

// GetIncome 获取收入记录详情
func (s *incomeService) GetIncome(id uint) (*model.Income, error) {
	income, err := s.incomeRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("收入记录不存在")
		}
		return nil, fmt.Errorf("获取收入记录失败: %w", err)
	}
	return income, nil
}

// UpdateIncome 更新收入记录
func (s *incomeService) UpdateIncome(id uint, req *model.UpdateIncomeRequest) (*model.Income, error) {
	income, err := s.incomeRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("收入记录不存在")
		}
		return nil, fmt.Errorf("获取收入记录失败: %w", err)
	}

	oldAmount := income.Amount
	invoiceID := income.InvoiceID

	// 更新字段
	if req.Amount != nil {
		// 验证新金额
		invoice, err := s.invoiceRepo.GetByID(invoiceID)
		if err != nil {
			return nil, fmt.Errorf("验证发票失败: %w", err)
		}

		// 计算除了当前记录外的其他支付总额
		otherPaidAmount := invoice.PaidAmount - oldAmount
		remainingAmount := invoice.Amount - otherPaidAmount

		if *req.Amount > remainingAmount {
			return nil, fmt.Errorf("支付金额不能超过剩余未支付金额 %.2f", remainingAmount)
		}

		income.Amount = *req.Amount
	}

	if req.Date != nil {
		income.Date = *req.Date
	}

	if req.PaymentMethod != "" {
		if !isValidPaymentMethod(req.PaymentMethod) {
			return nil, errors.New("无效的支付方式")
		}
		income.PaymentMethod = req.PaymentMethod
	}

	if req.Notes != "" {
		income.Notes = req.Notes
	}

	// 保存更新
	if err := s.incomeRepo.Update(income); err != nil {
		return nil, fmt.Errorf("更新收入记录失败: %w", err)
	}

	// 如果金额发生变化，更新发票状态
	if req.Amount != nil && *req.Amount != oldAmount {
		if err := s.updateInvoiceAfterPayment(invoiceID); err != nil {
			fmt.Printf("更新发票状态失败: %v\n", err)
		}
	}

	return s.incomeRepo.GetByID(id)
}

// DeleteIncome 删除收入记录
func (s *incomeService) DeleteIncome(id uint) error {
	// 检查收入记录是否存在
	income, err := s.incomeRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("收入记录不存在")
		}
		return fmt.Errorf("获取收入记录失败: %w", err)
	}

	invoiceID := income.InvoiceID

	if err := s.incomeRepo.Delete(id); err != nil {
		return fmt.Errorf("删除收入记录失败: %w", err)
	}

	// 更新发票状态
	if err := s.updateInvoiceAfterPayment(invoiceID); err != nil {
		fmt.Printf("更新发票状态失败: %v\n", err)
	}

	return nil
}

// ListIncomes 获取收入记录列表
func (s *incomeService) ListIncomes(page, pageSize int) (*model.IncomeListResponse, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	incomes, total, err := s.incomeRepo.List(page, pageSize)
	if err != nil {
		return nil, fmt.Errorf("获取收入记录列表失败: %w", err)
	}

	// 转换为响应格式
	incomeResponses := make([]model.IncomeResponse, len(incomes))
	for i, income := range incomes {
		incomeResponses[i] = model.IncomeResponse{
			Income: &income,
		}
		if income.Invoice != nil {
			incomeResponses[i].InvoiceNumber = income.Invoice.InvoiceNumber
			if income.Invoice.Quote != nil {
				incomeResponses[i].QuoteNumber = income.Invoice.Quote.QuoteNumber
				if income.Invoice.Quote.Project != nil {
					incomeResponses[i].ProjectName = income.Invoice.Quote.Project.Name
					if income.Invoice.Quote.Project.Customer.ID != 0 {
						incomeResponses[i].CustomerName = income.Invoice.Quote.Project.Customer.Name
					}
				}
			}
		}
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))

	return &model.IncomeListResponse{
		Incomes:    incomeResponses,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// SearchIncomes 搜索收入记录
func (s *incomeService) SearchIncomes(req *model.IncomeSearchRequest) (*model.IncomeListResponse, error) {
	incomes, total, err := s.incomeRepo.Search(req)
	if err != nil {
		return nil, fmt.Errorf("搜索收入记录失败: %w", err)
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

	return &model.IncomeListResponse{
		Incomes:    incomes,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// GetIncomesByInvoice 获取发票的收入记录列表
func (s *incomeService) GetIncomesByInvoice(invoiceID uint, page, pageSize int) (*model.IncomeListResponse, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	// 验证发票是否存在
	if _, err := s.invoiceRepo.GetByID(invoiceID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("发票不存在")
		}
		return nil, fmt.Errorf("验证发票失败: %w", err)
	}

	incomes, total, err := s.incomeRepo.GetByInvoiceID(invoiceID, page, pageSize)
	if err != nil {
		return nil, fmt.Errorf("获取发票收入记录列表失败: %w", err)
	}

	// 转换为响应格式
	incomeResponses := make([]model.IncomeResponse, len(incomes))
	for i, income := range incomes {
		incomeResponses[i] = model.IncomeResponse{
			Income: &income,
		}
		if income.Invoice != nil {
			incomeResponses[i].InvoiceNumber = income.Invoice.InvoiceNumber
		}
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))

	return &model.IncomeListResponse{
		Incomes:    incomeResponses,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// GetIncomeStats 获取收入统计
func (s *incomeService) GetIncomeStats() (*model.IncomeStats, error) {
	stats, err := s.incomeRepo.GetStats()
	if err != nil {
		return nil, fmt.Errorf("获取收入统计失败: %w", err)
	}
	return stats, nil
}

// GetMonthlyStats 获取月度统计
func (s *incomeService) GetMonthlyStats(year int) ([]model.MonthlyIncomeStats, error) {
	stats, err := s.incomeRepo.GetMonthlyStats(year)
	if err != nil {
		return nil, fmt.Errorf("获取月度统计失败: %w", err)
	}
	return stats, nil
}

// updateInvoiceAfterPayment 支付后更新发票状态
func (s *incomeService) updateInvoiceAfterPayment(invoiceID uint) error {
	// 获取发票信息
	invoice, err := s.invoiceRepo.GetByID(invoiceID)
	if err != nil {
		return err
	}

	// 计算总支付金额
	totalPaid, err := s.incomeRepo.GetTotalByInvoiceID(invoiceID)
	if err != nil {
		return err
	}

	// 更新已支付金额
	if err := s.invoiceRepo.UpdatePaidAmount(invoiceID, totalPaid); err != nil {
		return err
	}

	// 更新状态
	var newStatus string
	if totalPaid >= invoice.Amount {
		newStatus = model.InvoiceStatusPaid
	} else if totalPaid > 0 {
		newStatus = model.InvoiceStatusPartiallyPaid
	} else {
		newStatus = model.InvoiceStatusUnpaid
	}

	return s.invoiceRepo.UpdateStatus(invoiceID, newStatus)
}

// isValidPaymentMethod 验证支付方式是否有效
func isValidPaymentMethod(method string) bool {
	validMethods := []string{
		model.PaymentMethodCash,
		model.PaymentMethodBank,
		model.PaymentMethodCredit,
		model.PaymentMethodOther,
	}
	
	for _, validMethod := range validMethods {
		if method == validMethod {
			return true
		}
	}
	return false
}