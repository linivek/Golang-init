package service

import (
	"backend-app/internal/model"
	"backend-app/internal/repository"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// QuoteService 报价服务接口
type QuoteService interface {
	CreateQuote(req *model.CreateQuoteRequest) (*model.Quote, error)
	GetQuote(id uint) (*model.Quote, error)
	GetQuoteByNumber(quoteNumber string) (*model.Quote, error)
	UpdateQuote(id uint, req *model.UpdateQuoteRequest) (*model.Quote, error)
	DeleteQuote(id uint) error
	ListQuotes(page, pageSize int) (*model.QuoteListResponse, error)
	SearchQuotes(req *model.QuoteSearchRequest) (*model.QuoteListResponse, error)
	GetQuotesByProject(projectID uint, page, pageSize int) (*model.QuoteListResponse, error)
	GetQuoteStats() (*model.QuoteStats, error)
	UpdateQuoteStatus(id uint, status string) error
	RecalculateQuoteTotals(id uint) (*model.Quote, error)
	GenerateQuoteNumber(projectID uint) (string, error)
}

// quoteService 报价服务实现
type quoteService struct {
	quoteRepo   repository.QuoteRepository
	projectRepo repository.ProjectRepository
}

// NewQuoteService 创建报价服务实例
func NewQuoteService(quoteRepo repository.QuoteRepository, projectRepo repository.ProjectRepository) QuoteService {
	return &quoteService{
		quoteRepo:   quoteRepo,
		projectRepo: projectRepo,
	}
}

// CreateQuote 创建报价
func (s *quoteService) CreateQuote(req *model.CreateQuoteRequest) (*model.Quote, error) {
	// 验证项目是否存在
	_, err := s.projectRepo.GetByID(int(req.ProjectID))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("项目不存在")
		}
		return nil, fmt.Errorf("验证项目失败: %w", err)
	}

	// 如果没有提供报价编号，自动生成
	quoteNumber := req.QuoteNumber
	if quoteNumber == "" {
		quoteNumber, err = s.GenerateQuoteNumber(req.ProjectID)
		if err != nil {
			return nil, fmt.Errorf("生成报价编号失败: %w", err)
		}
	}

	// 检查报价编号是否已存在
	if _, err := s.quoteRepo.GetByQuoteNumber(quoteNumber); err == nil {
		return nil, errors.New("报价编号已存在")
	}

	quote := &model.Quote{
		ProjectID:   req.ProjectID,
		QuoteNumber: quoteNumber,
		Details:     req.Details,
		Status:      model.QuoteStatusDraft,
	}

	// 设置日期
	if req.Date != nil {
		quote.Date = *req.Date
	} else {
		quote.Date = time.Now()
	}

	// 设置有效期
	if req.ValidUntil != nil {
		quote.ValidUntil = req.ValidUntil
	}

	// 设置状态
	if req.Status != "" {
		if !isValidQuoteStatus(req.Status) {
			return nil, errors.New("无效的报价状态")
		}
		quote.Status = req.Status
	}

	// 创建报价
	if err := s.quoteRepo.Create(quote); err != nil {
		return nil, fmt.Errorf("创建报价失败: %w", err)
	}

	// 计算总额
	if err := s.quoteRepo.CalculateTotals(quote.ID); err != nil {
		// 记录错误但不影响创建
		fmt.Printf("计算报价总额失败: %v\n", err)
	}

	// 重新获取完整信息
	return s.quoteRepo.GetByID(quote.ID)
}

// GetQuote 获取报价详情
func (s *quoteService) GetQuote(id uint) (*model.Quote, error) {
	quote, err := s.quoteRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("报价不存在")
		}
		return nil, fmt.Errorf("获取报价失败: %w", err)
	}
	return quote, nil
}

// GetQuoteByNumber 根据编号获取报价
func (s *quoteService) GetQuoteByNumber(quoteNumber string) (*model.Quote, error) {
	quote, err := s.quoteRepo.GetByQuoteNumber(quoteNumber)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("报价不存在")
		}
		return nil, fmt.Errorf("获取报价失败: %w", err)
	}
	return quote, nil
}

// UpdateQuote 更新报价
func (s *quoteService) UpdateQuote(id uint, req *model.UpdateQuoteRequest) (*model.Quote, error) {
	quote, err := s.quoteRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("报价不存在")
		}
		return nil, fmt.Errorf("获取报价失败: %w", err)
	}

	// 更新字段
	if req.QuoteNumber != "" {
		// 检查新编号是否已被其他报价使用
		if existingQuote, err := s.quoteRepo.GetByQuoteNumber(req.QuoteNumber); err == nil && existingQuote.ID != id {
			return nil, errors.New("报价编号已存在")
		}
		quote.QuoteNumber = req.QuoteNumber
	}

	if req.Date != nil {
		quote.Date = *req.Date
	}

	if req.ValidUntil != nil {
		quote.ValidUntil = req.ValidUntil
	}

	if req.Details != "" {
		quote.Details = req.Details
	}

	if req.Status != "" {
		if !isValidQuoteStatus(req.Status) {
			return nil, errors.New("无效的报价状态")
		}
		quote.Status = req.Status
	}

	// 保存更新
	if err := s.quoteRepo.Update(quote); err != nil {
		return nil, fmt.Errorf("更新报价失败: %w", err)
	}

	return s.quoteRepo.GetByID(id)
}

// DeleteQuote 删除报价
func (s *quoteService) DeleteQuote(id uint) error {
	// 检查报价是否存在
	if _, err := s.quoteRepo.GetByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("报价不存在")
		}
		return fmt.Errorf("获取报价失败: %w", err)
	}

	if err := s.quoteRepo.Delete(id); err != nil {
		return fmt.Errorf("删除报价失败: %w", err)
	}

	return nil
}

// ListQuotes 获取报价列表
func (s *quoteService) ListQuotes(page, pageSize int) (*model.QuoteListResponse, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	quotes, total, err := s.quoteRepo.List(page, pageSize)
	if err != nil {
		return nil, fmt.Errorf("获取报价列表失败: %w", err)
	}

	// 转换为响应格式
	quoteResponses := make([]model.QuoteResponse, len(quotes))
	for i, quote := range quotes {
		quoteResponses[i] = model.QuoteResponse{
			Quote: &quote,
		}
		if quote.Project != nil {
			quoteResponses[i].ProjectName = quote.Project.Name
			if quote.Project.Customer.ID != 0 {
				quoteResponses[i].CustomerName = quote.Project.Customer.Name
			}
		}
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))

	return &model.QuoteListResponse{
		Quotes:     quoteResponses,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// SearchQuotes 搜索报价
func (s *quoteService) SearchQuotes(req *model.QuoteSearchRequest) (*model.QuoteListResponse, error) {
	quotes, total, err := s.quoteRepo.Search(req)
	if err != nil {
		return nil, fmt.Errorf("搜索报价失败: %w", err)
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

	return &model.QuoteListResponse{
		Quotes:     quotes,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// GetQuotesByProject 获取项目的报价列表
func (s *quoteService) GetQuotesByProject(projectID uint, page, pageSize int) (*model.QuoteListResponse, error) {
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

	quotes, total, err := s.quoteRepo.GetByProjectID(projectID, page, pageSize)
	if err != nil {
		return nil, fmt.Errorf("获取项目报价列表失败: %w", err)
	}

	// 转换为响应格式
	quoteResponses := make([]model.QuoteResponse, len(quotes))
	for i, quote := range quotes {
		quoteResponses[i] = model.QuoteResponse{
			Quote: &quote,
		}
		if quote.Project != nil {
			quoteResponses[i].ProjectName = quote.Project.Name
		}
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))

	return &model.QuoteListResponse{
		Quotes:     quoteResponses,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// GetQuoteStats 获取报价统计
func (s *quoteService) GetQuoteStats() (*model.QuoteStats, error) {
	stats, err := s.quoteRepo.GetStats()
	if err != nil {
		return nil, fmt.Errorf("获取报价统计失败: %w", err)
	}
	return stats, nil
}

// UpdateQuoteStatus 更新报价状态
func (s *quoteService) UpdateQuoteStatus(id uint, status string) error {
	// 验证状态
	if !isValidQuoteStatus(status) {
		return errors.New("无效的报价状态")
	}

	// 检查报价是否存在
	if _, err := s.quoteRepo.GetByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("报价不存在")
		}
		return fmt.Errorf("获取报价失败: %w", err)
	}

	if err := s.quoteRepo.UpdateStatus(id, status); err != nil {
		return fmt.Errorf("更新报价状态失败: %w", err)
	}

	return nil
}

// RecalculateQuoteTotals 重新计算报价总额
func (s *quoteService) RecalculateQuoteTotals(id uint) (*model.Quote, error) {
	// 检查报价是否存在
	if _, err := s.quoteRepo.GetByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("报价不存在")
		}
		return nil, fmt.Errorf("获取报价失败: %w", err)
	}

	// 重新计算总额
	if err := s.quoteRepo.CalculateTotals(id); err != nil {
		return nil, fmt.Errorf("计算报价总额失败: %w", err)
	}

	// 返回更新后的报价
	return s.quoteRepo.GetByID(id)
}

// GenerateQuoteNumber 生成报价编号
func (s *quoteService) GenerateQuoteNumber(projectID uint) (string, error) {
	// 获取项目信息
	_, err := s.projectRepo.GetByID(int(projectID))
	if err != nil {
		return "", err
	}

	// 生成格式: QUO-YYYY-项目ID-序号
	year := time.Now().Year()
	
	// 查找该项目今年的报价数量
	searchReq := &model.QuoteSearchRequest{
		ProjectID: &projectID,
		DateFrom:  &time.Time{},
	}
	yearStart := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	searchReq.DateFrom = &yearStart
	
	_, total, err := s.quoteRepo.Search(searchReq)
	if err != nil {
		return "", err
	}

	sequence := total + 1
	quoteNumber := fmt.Sprintf("QUO-%d-%d-%03d", year, projectID, sequence)
	
	return quoteNumber, nil
}

// isValidQuoteStatus 验证报价状态是否有效
func isValidQuoteStatus(status string) bool {
	validStatuses := []string{
		model.QuoteStatusDraft,
		model.QuoteStatusSent,
		model.QuoteStatusAccepted,
		model.QuoteStatusRejected,
	}
	
	for _, validStatus := range validStatuses {
		if status == validStatus {
			return true
		}
	}
	return false
}