package service

import (
	"backend-app/internal/model"
	"backend-app/internal/repository"
	"errors"
	"fmt"
)

type UserService struct {
	userRepo *repository.UserRepository
}

func NewUserService() *UserService {
	return &UserService{
		userRepo: repository.NewUserRepository(),
	}
}

// CreateUser 创建用户
func (s *UserService) CreateUser(req model.CreateUserRequest) (*model.User, error) {
	// 验证请求数据
	if err := s.validateCreateUserRequest(req); err != nil {
		return nil, err
	}

	return s.userRepo.CreateUser(req)
}

// GetUserByID 根据ID获取用户
func (s *UserService) GetUserByID(id uint) (*model.User, error) {
	user, err := s.userRepo.GetUserByID(id)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}
	return user, nil
}

// GetUserByUsername 根据用户名获取用户
func (s *UserService) GetUserByUsername(username string) (*model.User, error) {
	return s.userRepo.GetUserByUsername(username)
}

// UpdateUser 更新用户
func (s *UserService) UpdateUser(id uint, req model.UpdateUserRequest) (*model.User, error) {
	// 验证用户是否存在
	existingUser, err := s.userRepo.GetUserByID(id)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// 如果更新邮箱，检查邮箱是否已被其他用户使用
	if req.Email != "" && req.Email != existingUser.Email {
		if _, err := s.userRepo.GetUserByEmail(req.Email); err == nil {
			return nil, errors.New("email already exists")
		}
	}

	return s.userRepo.UpdateUser(id, req)
}

// DeleteUser 删除用户
func (s *UserService) DeleteUser(id uint) error {
	// 验证用户是否存在
	_, err := s.userRepo.GetUserByID(id)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	return s.userRepo.DeleteUser(id)
}

// GetUsers 获取用户列表
func (s *UserService) GetUsers(page, size int) (*model.UserListResponse, error) {
	if page <= 0 {
		page = 1
	}
	if size <= 0 || size > 100 {
		size = 10
	}

	users, total, err := s.userRepo.GetUsers(page, size)
	if err != nil {
		return nil, err
	}

	return &model.UserListResponse{
		Users: users,
		Total: total,
		Page:  page,
		Size:  size,
	}, nil
}

// SearchUsers 搜索用户
func (s *UserService) SearchUsers(keyword string, page, size int) (*model.UserListResponse, error) {
	if page <= 0 {
		page = 1
	}
	if size <= 0 || size > 100 {
		size = 10
	}

	users, total, err := s.userRepo.SearchUsers(keyword, page, size)
	if err != nil {
		return nil, err
	}

	return &model.UserListResponse{
		Users: users,
		Total: total,
		Page:  page,
		Size:  size,
	}, nil
}

// ChangePassword 修改密码
func (s *UserService) ChangePassword(userID uint, oldPassword, newPassword string) error {
	user, err := s.userRepo.GetUserByID(userID)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	// 验证旧密码
	if !user.CheckPassword(oldPassword) {
		return errors.New("invalid old password")
	}

	return s.userRepo.ChangePassword(userID, newPassword)
}

// ActivateUser 激活用户
func (s *UserService) ActivateUser(id uint) error {
	_, err := s.userRepo.GetUserByID(id)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	return s.userRepo.ActivateUser(id)
}

// DeactivateUser 停用用户
func (s *UserService) DeactivateUser(id uint) error {
	_, err := s.userRepo.GetUserByID(id)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	return s.userRepo.DeactivateUser(id)
}

// BlockUser 封禁用户
func (s *UserService) BlockUser(id uint) error {
	_, err := s.userRepo.GetUserByID(id)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	return s.userRepo.BlockUser(id)
}

// GetUserStats 获取用户统计信息
func (s *UserService) GetUserStats() (map[string]interface{}, error) {
	totalUsers, err := s.userRepo.GetUserCount()
	if err != nil {
		return nil, err
	}

	activeUsers, err := s.userRepo.GetActiveUserCount()
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total_users":  totalUsers,
		"active_users": activeUsers,
	}, nil
}

// validateCreateUserRequest 验证创建用户请求
func (s *UserService) validateCreateUserRequest(req model.CreateUserRequest) error {
	if req.Username == "" {
		return errors.New("username is required")
	}
	if len(req.Username) < 3 || len(req.Username) > 50 {
		return errors.New("username must be between 3 and 50 characters")
	}
	if req.Email == "" {
		return errors.New("email is required")
	}
	if req.Password == "" {
		return errors.New("password is required")
	}
	if len(req.Password) < 6 {
		return errors.New("password must be at least 6 characters long")
	}
	if req.Role != "" && req.Role != model.UserRoleAdmin && req.Role != model.UserRoleUser {
		return errors.New("invalid user role")
	}
	return nil
}