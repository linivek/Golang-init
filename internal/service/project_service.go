package service

import (
	"backend-app/internal/model"
	"backend-app/internal/repository"
	"errors"
	"fmt"
	"math"
	"strings"
)

// ProjectService 项目业务逻辑层接口
type ProjectService interface {
	CreateProject(req *model.ProjectCreateRequest) (*model.ProjectResponse, error)
	GetProject(id int) (*model.ProjectResponse, error)
	GetProjects(page, limit int) (*model.ProjectListResponse, error)
	UpdateProject(id int, req *model.ProjectUpdateRequest) (*model.ProjectResponse, error)
	DeleteProject(id int) error
	SearchProjects(req *model.ProjectSearchRequest) (*model.ProjectListResponse, error)
	GetProjectStats() (*model.ProjectStats, error)
	GetProjectsByCustomer(customerID int, page, limit int) (*model.ProjectListResponse, error)
}

// projectService 项目业务逻辑层实现
type projectService struct {
	projectRepo  repository.ProjectRepository
	customerRepo repository.CustomerRepository
}

// NewProjectService 创建项目业务逻辑层实例
func NewProjectService(projectRepo repository.ProjectRepository, customerRepo repository.CustomerRepository) ProjectService {
	return &projectService{
		projectRepo:  projectRepo,
		customerRepo: customerRepo,
	}
}

// CreateProject 创建项目
func (s *projectService) CreateProject(req *model.ProjectCreateRequest) (*model.ProjectResponse, error) {
	// 验证必填字段
	if strings.TrimSpace(req.Name) == "" {
		return nil, errors.New("项目名称不能为空")
	}

	if req.CustomerID <= 0 {
		return nil, errors.New("客户ID不能为空")
	}

	// 验证客户是否存在
	_, err := s.customerRepo.GetByID(req.CustomerID)
	if err != nil {
		return nil, errors.New("客户不存在")
	}

	// 验证项目状态
	status := req.Status
	if status == "" {
		status = model.ProjectStatusPending
	}
	if !model.IsValidProjectStatus(status) {
		return nil, errors.New("无效的项目状态")
	}

	// 验证日期逻辑
	if req.StartDate != nil && req.EndDate != nil {
		if req.EndDate.Before(*req.StartDate) {
			return nil, errors.New("结束日期不能早于开始日期")
		}
	}

	// 创建项目模型
	project := &model.Project{
		CustomerID:  req.CustomerID,
		Name:        strings.TrimSpace(req.Name),
		Description: strings.TrimSpace(req.Description),
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
		Status:      status,
	}

	// 保存到数据库
	if err := s.projectRepo.Create(project); err != nil {
		return nil, fmt.Errorf("创建项目失败: %v", err)
	}

	// 获取完整的项目信息（包含客户信息）
	createdProject, err := s.projectRepo.GetByID(project.ID)
	if err != nil {
		return nil, fmt.Errorf("获取创建的项目失败: %v", err)
	}

	// 返回响应
	return s.convertToProjectResponse(createdProject), nil
}

// GetProject 获取项目详情
func (s *projectService) GetProject(id int) (*model.ProjectResponse, error) {
	if id <= 0 {
		return nil, errors.New("无效的项目ID")
	}

	project, err := s.projectRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("获取项目失败: %v", err)
	}

	return s.convertToProjectResponse(project), nil
}

// GetProjects 获取项目列表
func (s *projectService) GetProjects(page, limit int) (*model.ProjectListResponse, error) {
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

	projects, total, err := s.projectRepo.GetAll(page, limit)
	if err != nil {
		return nil, fmt.Errorf("获取项目列表失败: %v", err)
	}

	// 转换为响应格式
	var projectResponses []model.ProjectResponse
	for _, project := range projects {
		projectResponses = append(projectResponses, *s.convertToProjectResponse(&project))
	}

	// 计算总页数
	pages := int(math.Ceil(float64(total) / float64(limit)))

	return &model.ProjectListResponse{
		Projects: projectResponses,
		Total:    total,
		Page:     page,
		Limit:    limit,
		Pages:    pages,
	}, nil
}

// UpdateProject 更新项目
func (s *projectService) UpdateProject(id int, req *model.ProjectUpdateRequest) (*model.ProjectResponse, error) {
	if id <= 0 {
		return nil, errors.New("无效的项目ID")
	}

	// 获取现有项目
	project, err := s.projectRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("获取项目失败: %v", err)
	}

	// 验证项目状态
	if req.Status != "" && !model.IsValidProjectStatus(req.Status) {
		return nil, errors.New("无效的项目状态")
	}

	// 验证日期逻辑
	startDate := req.StartDate
	endDate := req.EndDate
	if startDate == nil {
		startDate = project.StartDate
	}
	if endDate == nil {
		endDate = project.EndDate
	}
	if startDate != nil && endDate != nil {
		if endDate.Before(*startDate) {
			return nil, errors.New("结束日期不能早于开始日期")
		}
	}

	// 更新字段
	if req.Name != "" {
		project.Name = strings.TrimSpace(req.Name)
	}
	project.Description = strings.TrimSpace(req.Description)
	if req.StartDate != nil {
		project.StartDate = req.StartDate
	}
	if req.EndDate != nil {
		project.EndDate = req.EndDate
	}
	if req.Status != "" {
		project.Status = req.Status
	}
	if req.TotalCost != 0 {
		project.TotalCost = req.TotalCost
	}
	if req.Subtotal != 0 {
		project.Subtotal = req.Subtotal
	}
	if req.GST != 0 {
		project.GST = req.GST
	}

	// 保存更新
	if err := s.projectRepo.Update(project); err != nil {
		return nil, fmt.Errorf("更新项目失败: %v", err)
	}

	// 重新获取项目信息
	updatedProject, err := s.projectRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("获取更新后的项目失败: %v", err)
	}

	return s.convertToProjectResponse(updatedProject), nil
}

// DeleteProject 删除项目
func (s *projectService) DeleteProject(id int) error {
	if id <= 0 {
		return errors.New("无效的项目ID")
	}

	// 检查项目是否存在
	_, err := s.projectRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("项目不存在: %v", err)
	}

	// 删除项目
	if err := s.projectRepo.Delete(id); err != nil {
		return fmt.Errorf("删除项目失败: %v", err)
	}

	return nil
}

// SearchProjects 搜索项目
func (s *projectService) SearchProjects(req *model.ProjectSearchRequest) (*model.ProjectListResponse, error) {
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

	projects, total, err := s.projectRepo.Search(req)
	if err != nil {
		return nil, fmt.Errorf("搜索项目失败: %v", err)
	}

	// 转换为响应格式
	var projectResponses []model.ProjectResponse
	for _, project := range projects {
		projectResponses = append(projectResponses, *s.convertToProjectResponse(&project))
	}

	// 计算总页数
	pages := int(math.Ceil(float64(total) / float64(req.Limit)))

	return &model.ProjectListResponse{
		Projects: projectResponses,
		Total:    total,
		Page:     req.Page,
		Limit:    req.Limit,
		Pages:    pages,
	}, nil
}

// GetProjectStats 获取项目统计信息
func (s *projectService) GetProjectStats() (*model.ProjectStats, error) {
	stats, err := s.projectRepo.GetStats()
	if err != nil {
		return nil, fmt.Errorf("获取项目统计失败: %v", err)
	}

	return stats, nil
}

// GetProjectsByCustomer 根据客户ID获取项目列表
func (s *projectService) GetProjectsByCustomer(customerID int, page, limit int) (*model.ProjectListResponse, error) {
	if customerID <= 0 {
		return nil, errors.New("无效的客户ID")
	}

	// 验证客户是否存在
	_, err := s.customerRepo.GetByID(customerID)
	if err != nil {
		return nil, errors.New("客户不存在")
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

	projects, total, err := s.projectRepo.GetByCustomerID(customerID, page, limit)
	if err != nil {
		return nil, fmt.Errorf("获取客户项目列表失败: %v", err)
	}

	// 转换为响应格式
	var projectResponses []model.ProjectResponse
	for _, project := range projects {
		projectResponses = append(projectResponses, *s.convertToProjectResponse(&project))
	}

	// 计算总页数
	pages := int(math.Ceil(float64(total) / float64(limit)))

	return &model.ProjectListResponse{
		Projects: projectResponses,
		Total:    total,
		Page:     page,
		Limit:    limit,
		Pages:    pages,
	}, nil
}

// convertToProjectResponse 转换为项目响应格式
func (s *projectService) convertToProjectResponse(project *model.Project) *model.ProjectResponse {
	// 转换子项
	var lineItems []model.LineItemResponse
	for _, lineItem := range project.LineItems {
		lineItems = append(lineItems, model.LineItemResponse{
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
		})
	}

	return &model.ProjectResponse{
		ID:          project.ID,
		CustomerID:  project.CustomerID,
		Name:        project.Name,
		Description: project.Description,
		StartDate:   project.StartDate,
		EndDate:     project.EndDate,
		Status:      project.Status,
		TotalCost:   project.TotalCost,
		Subtotal:    project.Subtotal,
		GST:         project.GST,
		CreatedAt:   project.CreatedAt,
		UpdatedAt:   project.UpdatedAt,
		Customer: model.CustomerResponse{
			ID:        project.Customer.ID,
			Name:      project.Customer.Name,
			Phone:     project.Customer.Phone,
			Email:     project.Customer.Email,
			Address:   project.Customer.Address,
			Notes:     project.Customer.Notes,
			CreatedAt: project.Customer.CreatedAt,
			UpdatedAt: project.Customer.UpdatedAt,
		},
		LineItems: lineItems,
	}
}