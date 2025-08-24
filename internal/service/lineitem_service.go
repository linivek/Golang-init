package service

import (
	"backend-app/internal/model"
	"backend-app/internal/repository"
	"errors"
	"fmt"
	"math"
	"strings"
)

// LineItemService 子项业务逻辑层接口
type LineItemService interface {
	CreateLineItem(req *model.LineItemCreateRequest) (*model.LineItemResponse, error)
	GetLineItem(id int) (*model.LineItemResponse, error)
	GetLineItems(page, limit int) (*model.LineItemListResponse, error)
	UpdateLineItem(id int, req *model.LineItemUpdateRequest) (*model.LineItemResponse, error)
	DeleteLineItem(id int) error
	SearchLineItems(req *model.LineItemSearchRequest) (*model.LineItemListResponse, error)
	GetLineItemsByProject(projectID int, page, limit int) (*model.LineItemListResponse, error)
	UpdateProjectCosts(projectID int) error
}

// lineItemService 子项业务逻辑层实现
type lineItemService struct {
	lineItemRepo repository.LineItemRepository
	projectRepo  repository.ProjectRepository
}

// NewLineItemService 创建子项业务逻辑层实例
func NewLineItemService(lineItemRepo repository.LineItemRepository, projectRepo repository.ProjectRepository) LineItemService {
	return &lineItemService{
		lineItemRepo: lineItemRepo,
		projectRepo:  projectRepo,
	}
}

// CreateLineItem 创建子项
func (s *lineItemService) CreateLineItem(req *model.LineItemCreateRequest) (*model.LineItemResponse, error) {
	// 验证必填字段
	if strings.TrimSpace(req.Description) == "" {
		return nil, errors.New("子项描述不能为空")
	}

	if req.ProjectID <= 0 {
		return nil, errors.New("项目ID不能为空")
	}

	if req.Quantity <= 0 {
		return nil, errors.New("数量必须大于0")
	}

	if req.UnitPrice < 0 {
		return nil, errors.New("单价不能为负数")
	}

	// 验证项目是否存在
	_, err := s.projectRepo.GetByID(req.ProjectID)
	if err != nil {
		return nil, errors.New("项目不存在")
	}

	// 验证分类
	if req.Category != "" && !model.IsValidLineItemCategory(req.Category) {
		return nil, errors.New("无效的子项分类")
	}

	// 创建子项模型
	lineItem := &model.LineItem{
		ProjectID:   req.ProjectID,
		Description: strings.TrimSpace(req.Description),
		Category:    req.Category,
		Quantity:    req.Quantity,
		UnitPrice:   req.UnitPrice,
		Notes:       strings.TrimSpace(req.Notes),
	}

	// 保存到数据库
	if err := s.lineItemRepo.Create(lineItem); err != nil {
		return nil, fmt.Errorf("创建子项失败: %v", err)
	}

	// 更新项目成本
	if err := s.UpdateProjectCosts(req.ProjectID); err != nil {
		// 记录错误但不影响子项创建
		fmt.Printf("Warning: Failed to update project costs: %v\n", err)
	}

	// 获取完整的子项信息
	createdLineItem, err := s.lineItemRepo.GetByID(lineItem.ID)
	if err != nil {
		return nil, fmt.Errorf("获取创建的子项失败: %v", err)
	}

	return s.convertToLineItemResponse(createdLineItem), nil
}

// GetLineItem 获取子项详情
func (s *lineItemService) GetLineItem(id int) (*model.LineItemResponse, error) {
	if id <= 0 {
		return nil, errors.New("无效的子项ID")
	}

	lineItem, err := s.lineItemRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("获取子项失败: %v", err)
	}

	return s.convertToLineItemResponse(lineItem), nil
}

// GetLineItems 获取子项列表
func (s *lineItemService) GetLineItems(page, limit int) (*model.LineItemListResponse, error) {
	// 设置默认分页参数
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100 // 限制最大每页数量
	}

	lineItems, total, err := s.lineItemRepo.GetAll(page, limit)
	if err != nil {
		return nil, fmt.Errorf("获取子项列表失败: %v", err)
	}

	// 转换为响应格式
	var lineItemResponses []model.LineItemResponse
	for _, lineItem := range lineItems {
		lineItemResponses = append(lineItemResponses, *s.convertToLineItemResponse(&lineItem))
	}

	// 计算总页数
	pages := int(math.Ceil(float64(total) / float64(limit)))

	return &model.LineItemListResponse{
		LineItems: lineItemResponses,
		Total:     total,
		Page:      page,
		Limit:     limit,
		Pages:     pages,
	}, nil
}

// UpdateLineItem 更新子项
func (s *lineItemService) UpdateLineItem(id int, req *model.LineItemUpdateRequest) (*model.LineItemResponse, error) {
	if id <= 0 {
		return nil, errors.New("无效的子项ID")
	}

	// 获取现有子项
	lineItem, err := s.lineItemRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("获取子项失败: %v", err)
	}

	// 验证分类
	if req.Category != "" && !model.IsValidLineItemCategory(req.Category) {
		return nil, errors.New("无效的子项分类")
	}

	// 验证数量和单价
	if req.Quantity != 0 && req.Quantity <= 0 {
		return nil, errors.New("数量必须大于0")
	}

	if req.UnitPrice != 0 && req.UnitPrice < 0 {
		return nil, errors.New("单价不能为负数")
	}

	// 更新字段
	if req.Description != "" {
		lineItem.Description = strings.TrimSpace(req.Description)
	}
	if req.Category != "" {
		lineItem.Category = req.Category
	}
	if req.Quantity != 0 {
		lineItem.Quantity = req.Quantity
	}
	if req.UnitPrice != 0 {
		lineItem.UnitPrice = req.UnitPrice
	}
	lineItem.Notes = strings.TrimSpace(req.Notes)

	// 保存更新
	if err := s.lineItemRepo.Update(lineItem); err != nil {
		return nil, fmt.Errorf("更新子项失败: %v", err)
	}

	// 更新项目成本
	if err := s.UpdateProjectCosts(lineItem.ProjectID); err != nil {
		// 记录错误但不影响子项更新
		fmt.Printf("Warning: Failed to update project costs: %v\n", err)
	}

	// 重新获取子项信息
	updatedLineItem, err := s.lineItemRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("获取更新后的子项失败: %v", err)
	}

	return s.convertToLineItemResponse(updatedLineItem), nil
}

// DeleteLineItem 删除子项
func (s *lineItemService) DeleteLineItem(id int) error {
	if id <= 0 {
		return errors.New("无效的子项ID")
	}

	// 检查子项是否存在并获取项目ID
	lineItem, err := s.lineItemRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("子项不存在: %v", err)
	}

	projectID := lineItem.ProjectID

	// 删除子项
	if err := s.lineItemRepo.Delete(id); err != nil {
		return fmt.Errorf("删除子项失败: %v", err)
	}

	// 更新项目成本
	if err := s.UpdateProjectCosts(projectID); err != nil {
		// 记录错误但不影响子项删除
		fmt.Printf("Warning: Failed to update project costs: %v\n", err)
	}

	return nil
}

// SearchLineItems 搜索子项
func (s *lineItemService) SearchLineItems(req *model.LineItemSearchRequest) (*model.LineItemListResponse, error) {
	// 设置默认分页参数
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Limit <= 0 {
		req.Limit = 10
	}
	if req.Limit > 100 {
		req.Limit = 100 // 限制最大每页数量
	}

	lineItems, total, err := s.lineItemRepo.Search(req)
	if err != nil {
		return nil, fmt.Errorf("搜索子项失败: %v", err)
	}

	// 转换为响应格式
	var lineItemResponses []model.LineItemResponse
	for _, lineItem := range lineItems {
		lineItemResponses = append(lineItemResponses, *s.convertToLineItemResponse(&lineItem))
	}

	// 计算总页数
	pages := int(math.Ceil(float64(total) / float64(req.Limit)))

	return &model.LineItemListResponse{
		LineItems: lineItemResponses,
		Total:     total,
		Page:      req.Page,
		Limit:     req.Limit,
		Pages:     pages,
	}, nil
}

// GetLineItemsByProject 根据项目ID获取子项列表
func (s *lineItemService) GetLineItemsByProject(projectID int, page, limit int) (*model.LineItemListResponse, error) {
	if projectID <= 0 {
		return nil, errors.New("无效的项目ID")
	}

	// 验证项目是否存在
	_, err := s.projectRepo.GetByID(projectID)
	if err != nil {
		return nil, errors.New("项目不存在")
	}

	// 设置默认分页参数
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100 // 限制最大每页数量
	}

	lineItems, total, err := s.lineItemRepo.GetByProjectID(projectID, page, limit)
	if err != nil {
		return nil, fmt.Errorf("获取项目子项列表失败: %v", err)
	}

	// 转换为响应格式
	var lineItemResponses []model.LineItemResponse
	for _, lineItem := range lineItems {
		lineItemResponses = append(lineItemResponses, *s.convertToLineItemResponse(&lineItem))
	}

	// 计算总页数
	pages := int(math.Ceil(float64(total) / float64(limit)))

	return &model.LineItemListResponse{
		LineItems: lineItemResponses,
		Total:     total,
		Page:      page,
		Limit:     limit,
		Pages:     pages,
	}, nil
}

// UpdateProjectCosts 更新项目成本
func (s *lineItemService) UpdateProjectCosts(projectID int) error {
	// 获取项目
	project, err := s.projectRepo.GetByID(projectID)
	if err != nil {
		return fmt.Errorf("获取项目失败: %v", err)
	}

	// 计算子项总价
	subtotal, err := s.lineItemRepo.GetTotalByProjectID(projectID)
	if err != nil {
		return fmt.Errorf("计算子项总价失败: %v", err)
	}

	// 计算GST (10%)
	gst := subtotal * 0.1
	totalCost := subtotal + gst

	// 更新项目成本
	project.Subtotal = subtotal
	project.GST = gst
	project.TotalCost = totalCost

	if err := s.projectRepo.Update(project); err != nil {
		return fmt.Errorf("更新项目成本失败: %v", err)
	}

	return nil
}

// convertToLineItemResponse 转换为子项响应格式
func (s *lineItemService) convertToLineItemResponse(lineItem *model.LineItem) *model.LineItemResponse {
	return &model.LineItemResponse{
		ID:          lineItem.ID,
		ProjectID:   lineItem.ProjectID,
		Description: lineItem.Description,
		Category:    lineItem.Category,
		Quantity:    lineItem.Quantity,
		UnitPrice:   lineItem.UnitPrice,
		TotalPrice:  lineItem.CalculateTotalPrice(),
		Notes:       lineItem.Notes,
		CreatedAt:   lineItem.CreatedAt,
		UpdatedAt:   lineItem.UpdatedAt,
	}
}