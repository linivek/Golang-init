package repository

import (
	"backend-app/internal/model"
	"time"

	"gorm.io/gorm"
)

// LineItemRepository 子项数据访问层接口
type LineItemRepository interface {
	Create(lineItem *model.LineItem) error
	GetByID(id int) (*model.LineItem, error)
	GetAll(page, limit int) ([]model.LineItem, int64, error)
	Update(lineItem *model.LineItem) error
	Delete(id int) error
	Search(req *model.LineItemSearchRequest) ([]model.LineItem, int64, error)
	GetByProjectID(projectID int, page, limit int) ([]model.LineItem, int64, error)
	GetTotalByProjectID(projectID int) (float64, error)
	DeleteByProjectID(projectID int) error
}

// lineItemRepository 子项数据访问层实现
type lineItemRepository struct {
	db *gorm.DB
}

// NewLineItemRepository 创建子项数据访问层实例
func NewLineItemRepository(db *gorm.DB) LineItemRepository {
	return &lineItemRepository{db: db}
}

// Create 创建子项
func (r *lineItemRepository) Create(lineItem *model.LineItem) error {
	return r.db.Create(lineItem).Error
}

// GetByID 根据ID获取子项
func (r *lineItemRepository) GetByID(id int) (*model.LineItem, error) {
	var lineItem model.LineItem
	err := r.db.Preload("Project").First(&lineItem, id).Error
	if err != nil {
		return nil, err
	}
	return &lineItem, nil
}

// GetAll 获取所有子项（分页）
func (r *lineItemRepository) GetAll(page, limit int) ([]model.LineItem, int64, error) {
	var lineItems []model.LineItem
	var total int64

	// 计算总数
	if err := r.db.Model(&model.LineItem{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * limit
	err := r.db.Preload("Project").
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&lineItems).Error

	return lineItems, total, err
}

// Update 更新子项
func (r *lineItemRepository) Update(lineItem *model.LineItem) error {
	lineItem.UpdatedAt = time.Now()
	return r.db.Save(lineItem).Error
}

// Delete 删除子项
func (r *lineItemRepository) Delete(id int) error {
	return r.db.Delete(&model.LineItem{}, id).Error
}

// Search 搜索子项
func (r *lineItemRepository) Search(req *model.LineItemSearchRequest) ([]model.LineItem, int64, error) {
	var lineItems []model.LineItem
	var total int64

	query := r.db.Model(&model.LineItem{}).Preload("Project")

	// 构建搜索条件
	if req.ProjectID > 0 {
		query = query.Where("project_id = ?", req.ProjectID)
	}
	if req.Description != "" {
		query = query.Where("description LIKE ?", "%"+req.Description+"%")
	}
	if req.Category != "" {
		query = query.Where("category = ?", req.Category)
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
		Find(&lineItems).Error

	return lineItems, total, err
}

// GetByProjectID 根据项目ID获取子项列表
func (r *lineItemRepository) GetByProjectID(projectID int, page, limit int) ([]model.LineItem, int64, error) {
	var lineItems []model.LineItem
	var total int64

	query := r.db.Model(&model.LineItem{}).Where("project_id = ?", projectID)

	// 计算总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * limit
	err := query.Preload("Project").
		Order("created_at ASC").
		Offset(offset).
		Limit(limit).
		Find(&lineItems).Error

	return lineItems, total, err
}

// GetTotalByProjectID 根据项目ID计算子项总价
func (r *lineItemRepository) GetTotalByProjectID(projectID int) (float64, error) {
	var total float64
	err := r.db.Model(&model.LineItem{}).
		Where("project_id = ?", projectID).
		Select("COALESCE(SUM(quantity * unit_price), 0)").
		Scan(&total).Error
	return total, err
}

// DeleteByProjectID 根据项目ID删除所有子项
func (r *lineItemRepository) DeleteByProjectID(projectID int) error {
	return r.db.Where("project_id = ?", projectID).Delete(&model.LineItem{}).Error
}