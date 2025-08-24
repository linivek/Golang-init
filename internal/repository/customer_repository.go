package repository

import (
	"backend-app/internal/model"
	"strings"
	"time"

	"gorm.io/gorm"
)

// CustomerRepository 客户数据访问层接口
type CustomerRepository interface {
	Create(customer *model.Customer) error
	GetByID(id int) (*model.Customer, error)
	GetAll(page, limit int) ([]model.Customer, int64, error)
	Update(customer *model.Customer) error
	Delete(id int) error
	Search(req *model.CustomerSearchRequest) ([]model.Customer, int64, error)
	GetStats() (*model.CustomerStats, error)
	ExistsByPhone(phone string, excludeID ...int) (bool, error)
	ExistsByEmail(email string, excludeID ...int) (bool, error)
}

// customerRepository 客户数据访问层实现
type customerRepository struct {
	db *gorm.DB
}

// NewCustomerRepository 创建客户数据访问层实例
func NewCustomerRepository(db *gorm.DB) CustomerRepository {
	return &customerRepository{db: db}
}

// Create 创建客户
func (r *customerRepository) Create(customer *model.Customer) error {
	return r.db.Create(customer).Error
}

// GetByID 根据ID获取客户
func (r *customerRepository) GetByID(id int) (*model.Customer, error) {
	var customer model.Customer
	err := r.db.First(&customer, id).Error
	if err != nil {
		return nil, err
	}
	return &customer, nil
}

// GetAll 获取所有客户（分页）
func (r *customerRepository) GetAll(page, limit int) ([]model.Customer, int64, error) {
	var customers []model.Customer
	var total int64

	// 计算总数
	if err := r.db.Model(&model.Customer{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * limit
	err := r.db.Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&customers).Error

	return customers, total, err
}

// Update 更新客户
func (r *customerRepository) Update(customer *model.Customer) error {
	customer.UpdatedAt = time.Now()
	return r.db.Save(customer).Error
}

// Delete 删除客户
func (r *customerRepository) Delete(id int) error {
	return r.db.Delete(&model.Customer{}, id).Error
}

// Search 搜索客户
func (r *customerRepository) Search(req *model.CustomerSearchRequest) ([]model.Customer, int64, error) {
	var customers []model.Customer
	var total int64

	query := r.db.Model(&model.Customer{})

	// 构建搜索条件
	if req.Name != "" {
		query = query.Where("name LIKE ?", "%"+req.Name+"%")
	}
	if req.Phone != "" {
		query = query.Where("phone LIKE ?", "%"+req.Phone+"%")
	}
	if req.Email != "" {
		query = query.Where("email LIKE ?", "%"+req.Email+"%")
	}
	if req.Address != "" {
		query = query.Where("address LIKE ?", "%"+req.Address+"%")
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
		Find(&customers).Error

	return customers, total, err
}

// GetStats 获取客户统计信息
func (r *customerRepository) GetStats() (*model.CustomerStats, error) {
	var stats model.CustomerStats

	// 总客户数
	if err := r.db.Model(&model.Customer{}).Count(&stats.TotalCustomers).Error; err != nil {
		return nil, err
	}

	// 本月新增客户数
	now := time.Now()
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	if err := r.db.Model(&model.Customer{}).
		Where("created_at >= ?", startOfMonth).
		Count(&stats.NewThisMonth).Error; err != nil {
		return nil, err
	}

	// 有电话的客户数
	if err := r.db.Model(&model.Customer{}).
		Where("phone IS NOT NULL AND phone != ''").
		Count(&stats.WithPhone).Error; err != nil {
		return nil, err
	}

	// 有邮箱的客户数
	if err := r.db.Model(&model.Customer{}).
		Where("email IS NOT NULL AND email != ''").
		Count(&stats.WithEmail).Error; err != nil {
		return nil, err
	}

	// 有地址的客户数
	if err := r.db.Model(&model.Customer{}).
		Where("address IS NOT NULL AND address != ''").
		Count(&stats.WithAddress).Error; err != nil {
		return nil, err
	}

	// 最近的客户（最近5个）
	var recentCustomers []model.Customer
	if err := r.db.Order("created_at DESC").
		Limit(5).
		Find(&recentCustomers).Error; err != nil {
		return nil, err
	}

	// 转换为响应格式
	for _, customer := range recentCustomers {
		stats.RecentCustomers = append(stats.RecentCustomers, model.CustomerResponse{
			ID:        customer.ID,
			Name:      customer.Name,
			Phone:     customer.Phone,
			Email:     customer.Email,
			Address:   customer.Address,
			Notes:     customer.Notes,
			CreatedAt: customer.CreatedAt,
			UpdatedAt: customer.UpdatedAt,
		})
	}

	return &stats, nil
}

// ExistsByPhone 检查电话是否已存在
func (r *customerRepository) ExistsByPhone(phone string, excludeID ...int) (bool, error) {
	if phone == "" {
		return false, nil
	}

	query := r.db.Model(&model.Customer{}).Where("phone = ?", phone)
	
	// 如果提供了排除ID（用于更新时检查）
	if len(excludeID) > 0 && excludeID[0] > 0 {
		query = query.Where("id != ?", excludeID[0])
	}

	var count int64
	err := query.Count(&count).Error
	return count > 0, err
}

// ExistsByEmail 检查邮箱是否已存在
func (r *customerRepository) ExistsByEmail(email string, excludeID ...int) (bool, error) {
	if email == "" {
		return false, nil
	}

	// 邮箱不区分大小写
	email = strings.ToLower(email)
	query := r.db.Model(&model.Customer{}).Where("LOWER(email) = ?", email)
	
	// 如果提供了排除ID（用于更新时检查）
	if len(excludeID) > 0 && excludeID[0] > 0 {
		query = query.Where("id != ?", excludeID[0])
	}

	var count int64
	err := query.Count(&count).Error
	return count > 0, err
}