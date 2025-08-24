package repository

import (
	"backend-app/internal/model"
	"backend-app/pkg/database"
	"errors"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository() *UserRepository {
	return &UserRepository{
		db: database.GetDB(),
	}
}

// CreateUser 创建用户
func (r *UserRepository) CreateUser(req model.CreateUserRequest) (*model.User, error) {
	// 检查用户名是否已存在
	var existingUser model.User
	if err := r.db.Where("username = ? OR email = ?", req.Username, req.Email).First(&existingUser).Error; err == nil {
		return nil, errors.New("username or email already exists")
	}

	user := model.User{
		Username:  req.Username,
		Email:     req.Email,
		Role:      req.Role,
		Status:    model.UserStatusActive, // 设置默认状态
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Phone:     req.Phone,
	}

	// 使用模型的 HashPassword 方法
	if err := user.HashPassword(req.Password); err != nil {
		return nil, err
	}

	// 验证用户数据
	if err := user.Validate(); err != nil {
		return nil, err
	}

	if err := r.db.Create(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// GetUserByID 根据ID获取用户
func (r *UserRepository) GetUserByID(id uint) (*model.User, error) {
	var user model.User
	if err := r.db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByUsername 根据用户名获取用户
func (r *UserRepository) GetUserByUsername(username string) (*model.User, error) {
	var user model.User
	if err := r.db.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByEmail 根据邮箱获取用户
func (r *UserRepository) GetUserByEmail(email string) (*model.User, error) {
	var user model.User
	if err := r.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateUser 更新用户
func (r *UserRepository) UpdateUser(id uint, req model.UpdateUserRequest) (*model.User, error) {
	var user model.User
	if err := r.db.First(&user, id).Error; err != nil {
		return nil, err
	}

	// 更新字段
	if req.Email != "" {
		user.Email = req.Email
	}
	if req.Role != "" {
		user.Role = req.Role
	}
	if req.Status != "" {
		user.Status = req.Status
	}
	if req.FirstName != "" {
		user.FirstName = req.FirstName
	}
	if req.LastName != "" {
		user.LastName = req.LastName
	}
	if req.Phone != "" {
		user.Phone = req.Phone
	}
	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}

	if err := r.db.Save(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// DeleteUser 删除用户（软删除）
func (r *UserRepository) DeleteUser(id uint) error {
	return r.db.Delete(&model.User{}, id).Error
}

// GetUsers 获取用户列表
func (r *UserRepository) GetUsers(page, size int) ([]model.User, int64, error) {
	var users []model.User
	var total int64

	// 计算总数
	if err := r.db.Model(&model.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * size
	if err := r.db.Offset(offset).Limit(size).Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// ValidatePassword 验证密码
func (r *UserRepository) ValidatePassword(user *model.User, password string) bool {
	return user.CheckPassword(password)
}

// UpdateLastLogin 更新最后登录时间
func (r *UserRepository) UpdateLastLogin(userID uint) error {
	var user model.User
	if err := r.db.First(&user, userID).Error; err != nil {
		return err
	}
	
	user.UpdateLastLogin()
	return r.db.Save(&user).Error
}

// GetUsersByRole 根据角色获取用户列表
func (r *UserRepository) GetUsersByRole(role string, page, size int) ([]model.User, int64, error) {
	var users []model.User
	var total int64

	query := r.db.Model(&model.User{}).Where("role = ?", role)

	// 计算总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * size
	if err := query.Offset(offset).Limit(size).Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// GetUsersByStatus 根据状态获取用户列表
func (r *UserRepository) GetUsersByStatus(status string, page, size int) ([]model.User, int64, error) {
	var users []model.User
	var total int64

	query := r.db.Model(&model.User{}).Where("status = ?", status)

	// 计算总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * size
	if err := query.Offset(offset).Limit(size).Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// SearchUsers 搜索用户
func (r *UserRepository) SearchUsers(keyword string, page, size int) ([]model.User, int64, error) {
	var users []model.User
	var total int64

	searchPattern := "%" + keyword + "%"
	query := r.db.Model(&model.User{}).Where(
		"username ILIKE ? OR email ILIKE ? OR first_name ILIKE ? OR last_name ILIKE ?",
		searchPattern, searchPattern, searchPattern, searchPattern,
	)

	// 计算总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * size
	if err := query.Offset(offset).Limit(size).Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// ChangePassword 修改密码
func (r *UserRepository) ChangePassword(userID uint, newPassword string) error {
	var user model.User
	if err := r.db.First(&user, userID).Error; err != nil {
		return err
	}

	if err := user.HashPassword(newPassword); err != nil {
		return err
	}

	return r.db.Model(&user).Update("password", user.Password).Error
}

// ActivateUser 激活用户
func (r *UserRepository) ActivateUser(userID uint) error {
	return r.db.Model(&model.User{}).Where("id = ?", userID).Update("status", model.UserStatusActive).Error
}

// DeactivateUser 停用用户
func (r *UserRepository) DeactivateUser(userID uint) error {
	return r.db.Model(&model.User{}).Where("id = ?", userID).Update("status", model.UserStatusInactive).Error
}

// BlockUser 封禁用户
func (r *UserRepository) BlockUser(userID uint) error {
	return r.db.Model(&model.User{}).Where("id = ?", userID).Update("status", model.UserStatusBlocked).Error
}

// GetUserCount 获取用户总数
func (r *UserRepository) GetUserCount() (int64, error) {
	var count int64
	err := r.db.Model(&model.User{}).Count(&count).Error
	return count, err
}

// GetActiveUserCount 获取活跃用户数
func (r *UserRepository) GetActiveUserCount() (int64, error) {
	var count int64
	err := r.db.Model(&model.User{}).Where("status = ?", model.UserStatusActive).Count(&count).Error
	return count, err
}