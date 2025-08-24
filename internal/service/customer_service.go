package service

import (
	"backend-app/internal/model"
	"backend-app/internal/repository"
	"errors"
	"fmt"
	"math"
	"strings"
)

// CustomerService 客户业务逻辑层接口
type CustomerService interface {
	CreateCustomer(req *model.CustomerCreateRequest) (*model.CustomerResponse, error)
	GetCustomer(id int) (*model.CustomerResponse, error)
	GetCustomers(page, limit int) (*model.CustomerListResponse, error)
	UpdateCustomer(id int, req *model.CustomerUpdateRequest) (*model.CustomerResponse, error)
	DeleteCustomer(id int) error
	SearchCustomers(req *model.CustomerSearchRequest) (*model.CustomerListResponse, error)
	GetCustomerStats() (*model.CustomerStats, error)
}

// customerService 客户业务逻辑层实现
type customerService struct {
	customerRepo repository.CustomerRepository
}

// NewCustomerService 创建客户业务逻辑层实例
func NewCustomerService(customerRepo repository.CustomerRepository) CustomerService {
	return &customerService{
		customerRepo: customerRepo,
	}
}

// CreateCustomer 创建客户
func (s *customerService) CreateCustomer(req *model.CustomerCreateRequest) (*model.CustomerResponse, error) {
	// 验证必填字段
	if strings.TrimSpace(req.Name) == "" {
		return nil, errors.New("客户姓名不能为空")
	}

	// 验证电话唯一性
	if req.Phone != "" {
		exists, err := s.customerRepo.ExistsByPhone(req.Phone)
		if err != nil {
			return nil, fmt.Errorf("检查电话号码失败: %v", err)
		}
		if exists {
			return nil, errors.New("该电话号码已被使用")
		}
	}

	// 验证邮箱唯一性
	if req.Email != "" {
		exists, err := s.customerRepo.ExistsByEmail(req.Email)
		if err != nil {
			return nil, fmt.Errorf("检查邮箱地址失败: %v", err)
		}
		if exists {
			return nil, errors.New("该邮箱地址已被使用")
		}
	}

	// 创建客户模型
	customer := &model.Customer{
		Name:    strings.TrimSpace(req.Name),
		Phone:   strings.TrimSpace(req.Phone),
		Email:   strings.TrimSpace(strings.ToLower(req.Email)),
		Address: strings.TrimSpace(req.Address),
		Notes:   strings.TrimSpace(req.Notes),
	}

	// 保存到数据库
	if err := s.customerRepo.Create(customer); err != nil {
		return nil, fmt.Errorf("创建客户失败: %v", err)
	}

	// 返回响应
	return &model.CustomerResponse{
		ID:        customer.ID,
		Name:      customer.Name,
		Phone:     customer.Phone,
		Email:     customer.Email,
		Address:   customer.Address,
		Notes:     customer.Notes,
		CreatedAt: customer.CreatedAt,
		UpdatedAt: customer.UpdatedAt,
	}, nil
}

// GetCustomer 获取客户详情
func (s *customerService) GetCustomer(id int) (*model.CustomerResponse, error) {
	if id <= 0 {
		return nil, errors.New("无效的客户ID")
	}

	customer, err := s.customerRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("获取客户失败: %v", err)
	}

	return &model.CustomerResponse{
		ID:        customer.ID,
		Name:      customer.Name,
		Phone:     customer.Phone,
		Email:     customer.Email,
		Address:   customer.Address,
		Notes:     customer.Notes,
		CreatedAt: customer.CreatedAt,
		UpdatedAt: customer.UpdatedAt,
	}, nil
}

// GetCustomers 获取客户列表
func (s *customerService) GetCustomers(page, limit int) (*model.CustomerListResponse, error) {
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

	customers, total, err := s.customerRepo.GetAll(page, limit)
	if err != nil {
		return nil, fmt.Errorf("获取客户列表失败: %v", err)
	}

	// 转换为响应格式
	var customerResponses []model.CustomerResponse
	for _, customer := range customers {
		customerResponses = append(customerResponses, model.CustomerResponse{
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

	// 计算总页数
	pages := int(math.Ceil(float64(total) / float64(limit)))

	return &model.CustomerListResponse{
		Customers: customerResponses,
		Total:     total,
		Page:      page,
		Limit:     limit,
		Pages:     pages,
	}, nil
}

// UpdateCustomer 更新客户
func (s *customerService) UpdateCustomer(id int, req *model.CustomerUpdateRequest) (*model.CustomerResponse, error) {
	if id <= 0 {
		return nil, errors.New("无效的客户ID")
	}

	// 获取现有客户
	customer, err := s.customerRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("获取客户失败: %v", err)
	}

	// 验证电话唯一性（排除当前客户）
	if req.Phone != "" && req.Phone != customer.Phone {
		exists, err := s.customerRepo.ExistsByPhone(req.Phone, id)
		if err != nil {
			return nil, fmt.Errorf("检查电话号码失败: %v", err)
		}
		if exists {
			return nil, errors.New("该电话号码已被使用")
		}
	}

	// 验证邮箱唯一性（排除当前客户）
	if req.Email != "" && strings.ToLower(req.Email) != strings.ToLower(customer.Email) {
		exists, err := s.customerRepo.ExistsByEmail(req.Email, id)
		if err != nil {
			return nil, fmt.Errorf("检查邮箱地址失败: %v", err)
		}
		if exists {
			return nil, errors.New("该邮箱地址已被使用")
		}
	}

	// 更新字段
	if req.Name != "" {
		customer.Name = strings.TrimSpace(req.Name)
	}
	customer.Phone = strings.TrimSpace(req.Phone)
	customer.Email = strings.TrimSpace(strings.ToLower(req.Email))
	customer.Address = strings.TrimSpace(req.Address)
	customer.Notes = strings.TrimSpace(req.Notes)

	// 保存更新
	if err := s.customerRepo.Update(customer); err != nil {
		return nil, fmt.Errorf("更新客户失败: %v", err)
	}

	return &model.CustomerResponse{
		ID:        customer.ID,
		Name:      customer.Name,
		Phone:     customer.Phone,
		Email:     customer.Email,
		Address:   customer.Address,
		Notes:     customer.Notes,
		CreatedAt: customer.CreatedAt,
		UpdatedAt: customer.UpdatedAt,
	}, nil
}

// DeleteCustomer 删除客户
func (s *customerService) DeleteCustomer(id int) error {
	if id <= 0 {
		return errors.New("无效的客户ID")
	}

	// 检查客户是否存在
	_, err := s.customerRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("客户不存在: %v", err)
	}

	// 删除客户
	if err := s.customerRepo.Delete(id); err != nil {
		return fmt.Errorf("删除客户失败: %v", err)
	}

	return nil
}

// SearchCustomers 搜索客户
func (s *customerService) SearchCustomers(req *model.CustomerSearchRequest) (*model.CustomerListResponse, error) {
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

	customers, total, err := s.customerRepo.Search(req)
	if err != nil {
		return nil, fmt.Errorf("搜索客户失败: %v", err)
	}

	// 转换为响应格式
	var customerResponses []model.CustomerResponse
	for _, customer := range customers {
		customerResponses = append(customerResponses, model.CustomerResponse{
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

	// 计算总页数
	pages := int(math.Ceil(float64(total) / float64(req.Limit)))

	return &model.CustomerListResponse{
		Customers: customerResponses,
		Total:     total,
		Page:      req.Page,
		Limit:     req.Limit,
		Pages:     pages,
	}, nil
}

// GetCustomerStats 获取客户统计信息
func (s *customerService) GetCustomerStats() (*model.CustomerStats, error) {
	stats, err := s.customerRepo.GetStats()
	if err != nil {
		return nil, fmt.Errorf("获取客户统计失败: %v", err)
	}

	return stats, nil
}