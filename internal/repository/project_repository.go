package repository

import (
	"backend-app/internal/model"
	"time"

	"gorm.io/gorm"
)

// ProjectRepository 项目数据访问层接口
type ProjectRepository interface {
	Create(project *model.Project) error
	GetByID(id int) (*model.Project, error)
	GetAll(page, limit int) ([]model.Project, int64, error)
	Update(project *model.Project) error
	Delete(id int) error
	Search(req *model.ProjectSearchRequest) ([]model.Project, int64, error)
	GetStats() (*model.ProjectStats, error)
	GetByCustomerID(customerID int, page, limit int) ([]model.Project, int64, error)
}

// projectRepository 项目数据访问层实现
type projectRepository struct {
	db *gorm.DB
}

// NewProjectRepository 创建项目数据访问层实例
func NewProjectRepository(db *gorm.DB) ProjectRepository {
	return &projectRepository{db: db}
}

// Create 创建项目
func (r *projectRepository) Create(project *model.Project) error {
	return r.db.Create(project).Error
}

// GetByID 根据ID获取项目
func (r *projectRepository) GetByID(id int) (*model.Project, error) {
	var project model.Project
	err := r.db.Preload("Customer").First(&project, id).Error
	if err != nil {
		return nil, err
	}
	return &project, nil
}

// GetAll 获取所有项目（分页）
func (r *projectRepository) GetAll(page, limit int) ([]model.Project, int64, error) {
	var projects []model.Project
	var total int64

	// 计算总数
	if err := r.db.Model(&model.Project{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * limit
	err := r.db.Preload("Customer").
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&projects).Error

	return projects, total, err
}

// Update 更新项目
func (r *projectRepository) Update(project *model.Project) error {
	project.UpdatedAt = time.Now()
	return r.db.Save(project).Error
}

// Delete 删除项目
func (r *projectRepository) Delete(id int) error {
	return r.db.Delete(&model.Project{}, id).Error
}

// Search 搜索项目
func (r *projectRepository) Search(req *model.ProjectSearchRequest) ([]model.Project, int64, error) {
	var projects []model.Project
	var total int64

	query := r.db.Model(&model.Project{}).Preload("Customer")

	// 构建搜索条件
	if req.CustomerID > 0 {
		query = query.Where("customer_id = ?", req.CustomerID)
	}
	if req.Name != "" {
		query = query.Where("name LIKE ?", "%"+req.Name+"%")
	}
	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}

	// 计算总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 设置默认分页参数
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Limit <= 0 {
		req.Limit = 10
	}

	// 分页查询
	offset := (req.Page - 1) * req.Limit
	err := query.Order("created_at DESC").
		Offset(offset).
		Limit(req.Limit).
		Find(&projects).Error

	return projects, total, err
}

// GetStats 获取项目统计信息
func (r *projectRepository) GetStats() (*model.ProjectStats, error) {
	var stats model.ProjectStats

	// 总项目数
	if err := r.db.Model(&model.Project{}).Count(&stats.TotalProjects).Error; err != nil {
		return nil, err
	}

	// 待开始项目数
	if err := r.db.Model(&model.Project{}).
		Where("status = ?", model.ProjectStatusPending).
		Count(&stats.PendingProjects).Error; err != nil {
		return nil, err
	}

	// 进行中项目数
	if err := r.db.Model(&model.Project{}).
		Where("status = ?", model.ProjectStatusOngoing).
		Count(&stats.OngoingProjects).Error; err != nil {
		return nil, err
	}

	// 已完成项目数
	if err := r.db.Model(&model.Project{}).
		Where("status = ?", model.ProjectStatusCompleted).
		Count(&stats.CompletedProjects).Error; err != nil {
		return nil, err
	}

	// 本月新增项目数
	now := time.Now()
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	if err := r.db.Model(&model.Project{}).
		Where("created_at >= ?", startOfMonth).
		Count(&stats.ProjectsThisMonth).Error; err != nil {
		return nil, err
	}

	// 最近的项目（最近5个）
	var recentProjects []model.Project
	if err := r.db.Preload("Customer").
		Order("created_at DESC").
		Limit(5).
		Find(&recentProjects).Error; err != nil {
		return nil, err
	}

	// 转换为响应格式
	for _, project := range recentProjects {
		stats.RecentProjects = append(stats.RecentProjects, model.ProjectResponse{
			ID:          project.ID,
			CustomerID:  project.CustomerID,
			Name:        project.Name,
			Description: project.Description,
			StartDate:   project.StartDate,
			EndDate:     project.EndDate,
			Status:      project.Status,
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
		})
	}

	return &stats, nil
}

// GetByCustomerID 根据客户ID获取项目列表
func (r *projectRepository) GetByCustomerID(customerID int, page, limit int) ([]model.Project, int64, error) {
	var projects []model.Project
	var total int64

	query := r.db.Model(&model.Project{}).Where("customer_id = ?", customerID)

	// 计算总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * limit
	err := query.Preload("Customer").
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&projects).Error

	return projects, total, err
}