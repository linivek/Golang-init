package service

import (
	"backend-app/internal/model"
	"backend-app/internal/repository"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// InvoiceService 发票服务接口
type InvoiceService interface {
	CreateInvoice(req *model.CreateInvoiceRequest) (*model.Invoice, error)
	CreateInvoiceFromQuote(quoteID uint) (*model.Invoice, error)
	GetInvoice(id uint) (*model.Invoice, error)
	GetInvoiceByNumber(invoiceNumber string) (*model.Invoice, error)
	UpdateInvoice(id uint, req *model.UpdateInvoiceRequest) (*model.Invoice, error)
	DeleteInvoice(id uint) error
	ListInvoices(page, pageSize int) (*model.InvoiceListResponse, error)
	SearchInvoices(req *model.InvoiceSearchRequest) (*model.InvoiceListResponse, error)
	GetInvoicesByQuote(quoteID uint, page, pageSize int) (*model.InvoiceListResponse, error)
	GetInvoiceStats() (*model.InvoiceStats, error)
	UpdateInvoiceStatus(id uint, status string) error
	RecalculatePaidAmount(id uint) (*model.Invoice, error)
	GenerateInvoiceNumber(quoteID uint) (string, error)
	UpdateOverdueInvoices() error
}

// invoiceService 发票服务实现
type invoiceService struct {
	invoiceRepo repository.InvoiceRepository
	quoteRepo   repository.QuoteRepository
	incomeRepo  repository.IncomeRepository
}

// NewInvoiceService 创建发票服务实例
func NewInvoiceService(invoiceRepo repository.InvoiceRepository, quoteRepo repository.QuoteRepository, incomeRepo repository.IncomeRepository) InvoiceService {
	return &invoiceService{
		invoiceRepo: invoiceRepo,
		quoteRepo:   quoteRepo,
		incomeRepo:  incomeRepo,
	}
}

// CreateInvoice 创建发票
func (s *invoiceService) CreateInvoice(req *model.CreateInvoiceRequest) (*model.Invoice, error) {
	// 验证报价是否存在
	quote, err := s.quoteRepo.GetByID(req.QuoteID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("报价不存在")
		}
		return nil, fmt.Errorf("验证报价失败: %w", err)
	}

	// 如果没有提供发票编号，自动生成
	invoiceNumber := req.InvoiceNumber
	if invoiceNumber == "" {
		invoiceNumber, err = s.GenerateInvoiceNumber(req.QuoteID)
		if err != nil {
			return nil, fmt.Errorf("生成发票编号失败: %w", err)
		}
	}

	// 检查发票编号是否已存在
	if _, err := s.invoiceRepo.GetByInvoiceNumber(invoiceNumber); err == nil {
		return nil, errors.New("发票编号已存在")
	}

	invoice := &model.Invoice{
		QuoteID:       req.QuoteID,
		InvoiceNumber: invoiceNumber,
		Notes:         req.Notes,
		Status:        model.InvoiceStatusUnpaid,
	}

	// 设置开具日期
	if req.IssuedDate != nil {
		invoice.IssuedDate = *req.IssuedDate
	} else {
		invoice.IssuedDate = time.Now()
	}

	// 设置到期日期
	if req.DueDate != nil {
		invoice.DueDate = req.DueDate
	}

	// 设置金额（如果没有提供，从报价复制）
	if req.Amount != nil {
		invoice.Amount = *req.Amount
	} else {
		invoice.Amount = quote.Total
	}

	// 创建发票
	if err := s.invoiceRepo.Create(invoice); err != nil {
		return nil, fmt.Errorf("创建发票失败: %w", err)
	}

	// 重新获取完整信息
	return s.invoiceRepo.GetByID(invoice.ID)
}

// CreateInvoiceFromQuote 从报价创建发票
func (s *invoiceService) CreateInvoiceFromQuote(quoteID uint) (*model.Invoice, error) {
	// 验证报价是否存在且已接受
	quote, err := s.quoteRepo.GetByID(quoteID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("报价不存在")
		}
		return nil, fmt.Errorf("验证报价失败: %w", err)
	}

	if quote.Status != model.QuoteStatusAccepted {
		return nil, errors.New("只能为已接受的报价创建发票")
	}

	// 生成发票编号
	invoiceNumber, err := s.GenerateInvoiceNumber(quoteID)
	if err != nil {
		return nil, fmt.Errorf("生成发票编号失败: %w", err)
	}

	invoice := &model.Invoice{
		QuoteID:       quoteID,
		InvoiceNumber: invoiceNumber,
		IssuedDate:    time.Now(),
		Amount:        quote.Total,
		Status:        model.InvoiceStatusUnpaid,
	}

	// 设置默认到期日期（30天后）
	dueDate := time.Now().AddDate(0, 0, 30)
	invoice.DueDate = &dueDate

	// 创建发票
	if err := s.invoiceRepo.Create(invoice); err != nil {
		return nil, fmt.Errorf("创建发票失败: %w", err)
	}

	return s.invoiceRepo.GetByID(invoice.ID)
}

// GetInvoice 获取发票详情
func (s *invoiceService) GetInvoice(id uint) (*model.Invoice, error) {
	invoice, err := s.invoiceRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("发票不存在")
		}
		return nil, fmt.Errorf("获取发票失败: %w", err)
	}
	return invoice, nil
}

// GetInvoiceByNumber 根据编号获取发票
func (s *invoiceService) GetInvoiceByNumber(invoiceNumber string) (*model.Invoice, error) {
	invoice, err := s.invoiceRepo.GetByInvoiceNumber(invoiceNumber)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("发票不存在")
		}
		return nil, fmt.Errorf("获取发票失败: %w", err)
	}
	return invoice, nil
}

// UpdateInvoice 更新发票
func (s *invoiceService) UpdateInvoice(id uint, req *model.UpdateInvoiceRequest) (*model.Invoice, error) {
	invoice, err := s.invoiceRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("发票不存在")
		}
		return nil, fmt.Errorf("获取发票失败: %w", err)
	}

	// 更新字段
	if req.InvoiceNumber != "" {
		// 检查新编号是否已被其他发票使用
		if existingInvoice, err := s.invoiceRepo.GetByInvoiceNumber(req.InvoiceNumber); err == nil && existingInvoice.ID != id {
			return nil, errors.New("发票编号已存在")
		}
		invoice.InvoiceNumber = req.InvoiceNumber
	}

	if req.IssuedDate != nil {
		invoice.IssuedDate = *req.IssuedDate
	}

	if req.DueDate != nil {
		invoice.DueDate = req.DueDate
	}

	if req.Amount != nil {
		invoice.Amount = *req.Amount
	}

	if req.Notes != "" {
		invoice.Notes = req.Notes
	}

	// 保存更新
	if err := s.invoiceRepo.Update(invoice); err != nil {
		return nil, fmt.Errorf("更新发票失败: %w", err)
	}

	return s.invoiceRepo.GetByID(id)
}

// DeleteInvoice 删除发票
func (s *invoiceService) DeleteInvoice(id uint) error {
	// 检查发票是否存在
	if _, err := s.invoiceRepo.GetByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("发票不存在")
		}
		return fmt.Errorf("获取发票失败: %w", err)
	}

	if err := s.invoiceRepo.Delete(id); err != nil {
		return fmt.Errorf("删除发票失败: %w", err)
	}

	return nil
}

// ListInvoices 获取发票列表
func (s *invoiceService) ListInvoices(page, pageSize int) (*model.InvoiceListResponse, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	invoices, total, err := s.invoiceRepo.List(page, pageSize)
	if err != nil {
		return nil, fmt.Errorf("获取发票列表失败: %w", err)
	}

	// 转换为响应格式
	invoiceResponses := make([]model.InvoiceResponse, len(invoices))
	for i, invoice := range invoices {
		invoiceResponses[i] = model.InvoiceResponse{
			Invoice:         &invoice,
			RemainingAmount: invoice.GetRemainingAmount(),
			IsOverdue:       invoice.IsOverdueNow(),
		}
		if invoice.Quote != nil {
			invoiceResponses[i].QuoteNumber = invoice.Quote.QuoteNumber
			if invoice.Quote.Project != nil {
				invoiceResponses[i].ProjectName = invoice.Quote.Project.Name
				if invoice.Quote.Project.Customer.ID != 0 {
					invoiceResponses[i].CustomerName = invoice.Quote.Project.Customer.Name
				}
			}
		}
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))

	return &model.InvoiceListResponse{
		Invoices:   invoiceResponses,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// SearchInvoices 搜索发票
func (s *invoiceService) SearchInvoices(req *model.InvoiceSearchRequest) (*model.InvoiceListResponse, error) {
	invoices, total, err := s.invoiceRepo.Search(req)
	if err != nil {
		return nil, fmt.Errorf("搜索发票失败: %w", err)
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

	return &model.InvoiceListResponse{
		Invoices:   invoices,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// GetInvoicesByQuote 获取报价的发票列表
func (s *invoiceService) GetInvoicesByQuote(quoteID uint, page, pageSize int) (*model.InvoiceListResponse, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	// 验证报价是否存在
	if _, err := s.quoteRepo.GetByID(quoteID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("报价不存在")
		}
		return nil, fmt.Errorf("验证报价失败: %w", err)
	}

	invoices, total, err := s.invoiceRepo.GetByQuoteID(quoteID, page, pageSize)
	if err != nil {
		return nil, fmt.Errorf("获取报价发票列表失败: %w", err)
	}

	// 转换为响应格式
	invoiceResponses := make([]model.InvoiceResponse, len(invoices))
	for i, invoice := range invoices {
		invoiceResponses[i] = model.InvoiceResponse{
			Invoice:         &invoice,
			RemainingAmount: invoice.GetRemainingAmount(),
			IsOverdue:       invoice.IsOverdueNow(),
		}
		if invoice.Quote != nil {
			invoiceResponses[i].QuoteNumber = invoice.Quote.QuoteNumber
		}
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))

	return &model.InvoiceListResponse{
		Invoices:   invoiceResponses,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// GetInvoiceStats 获取发票统计
func (s *invoiceService) GetInvoiceStats() (*model.InvoiceStats, error) {
	stats, err := s.invoiceRepo.GetStats()
	if err != nil {
		return nil, fmt.Errorf("获取发票统计失败: %w", err)
	}
	return stats, nil
}

// UpdateInvoiceStatus 更新发票状态
func (s *invoiceService) UpdateInvoiceStatus(id uint, status string) error {
	// 验证状态
	if !isValidInvoiceStatus(status) {
		return errors.New("无效的发票状态")
	}

	// 检查发票是否存在
	if _, err := s.invoiceRepo.GetByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("发票不存在")
		}
		return fmt.Errorf("获取发票失败: %w", err)
	}

	if err := s.invoiceRepo.UpdateStatus(id, status); err != nil {
		return fmt.Errorf("更新发票状态失败: %w", err)
	}

	return nil
}

// RecalculatePaidAmount 重新计算已支付金额
func (s *invoiceService) RecalculatePaidAmount(id uint) (*model.Invoice, error) {
	// 检查发票是否存在
	invoice, err := s.invoiceRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("发票不存在")
		}
		return nil, fmt.Errorf("获取发票失败: %w", err)
	}

	// 计算总支付金额
	totalPaid, err := s.incomeRepo.GetTotalByInvoiceID(id)
	if err != nil {
		return nil, fmt.Errorf("计算支付金额失败: %w", err)
	}

	// 更新已支付金额
	if err := s.invoiceRepo.UpdatePaidAmount(id, totalPaid); err != nil {
		return nil, fmt.Errorf("更新支付金额失败: %w", err)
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

	if err := s.invoiceRepo.UpdateStatus(id, newStatus); err != nil {
		return nil, fmt.Errorf("更新发票状态失败: %w", err)
	}

	// 返回更新后的发票
	return s.invoiceRepo.GetByID(id)
}

// GenerateInvoiceNumber 生成发票编号
func (s *invoiceService) GenerateInvoiceNumber(quoteID uint) (string, error) {
	// 验证报价是否存在
	_, err := s.quoteRepo.GetByID(quoteID)
	if err != nil {
		return "", err
	}

	// 生成格式: INV-YYYY-报价ID-序号
	year := time.Now().Year()
	
	// 查找该报价今年的发票数量
	searchReq := &model.InvoiceSearchRequest{
		QuoteID: &quoteID,
	}
	yearStart := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	searchReq.IssuedFrom = &yearStart
	
	_, total, err := s.invoiceRepo.Search(searchReq)
	if err != nil {
		return "", err
	}

	sequence := total + 1
	invoiceNumber := fmt.Sprintf("INV-%d-%d-%03d", year, quoteID, sequence)
	
	return invoiceNumber, nil
}

// UpdateOverdueInvoices 更新逾期发票状态
func (s *invoiceService) UpdateOverdueInvoices() error {
	return s.invoiceRepo.UpdateOverdueStatus()
}

// isValidInvoiceStatus 验证发票状态是否有效
func isValidInvoiceStatus(status string) bool {
	validStatuses := []string{
		model.InvoiceStatusUnpaid,
		model.InvoiceStatusPartiallyPaid,
		model.InvoiceStatusPaid,
		model.InvoiceStatusOverdue,
	}
	
	for _, validStatus := range validStatuses {
		if status == validStatus {
			return true
		}
	}
	return false
}