package service

import (
	"backend-app/internal/model"
	"backend-app/internal/repository"
	"backend-app/pkg/utils"
	"errors"
	"time"
)

type AuthService struct {
	userRepo *repository.UserRepository
}

func NewAuthService() *AuthService {
	return &AuthService{
		userRepo: repository.NewUserRepository(),
	}
}

// Login 用户登录
func (s *AuthService) Login(req model.LoginRequest) (*model.LoginResponse, error) {
	// 从数据库查询用户
	user, err := s.userRepo.GetUserByUsername(req.Username)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	// 检查用户状态
	if user.Status != "active" {
		return nil, errors.New("user account is inactive")
	}

	// 验证密码
	if !s.userRepo.ValidatePassword(user, req.Password) {
		return nil, errors.New("invalid credentials")
	}

	// 更新最后登录时间
	s.userRepo.UpdateLastLogin(user.ID)

	// 生成 JWT token
	token, expiresAt, err := utils.GenerateToken(*user)
	if err != nil {
		return nil, err
	}

	return &model.LoginResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      *user,
	}, nil
}

// GetUserByID 根据ID获取用户
func (s *AuthService) GetUserByID(id uint) (*model.User, error) {
	return s.userRepo.GetUserByID(id)
}

// GetUserByToken 通过 token 获取用户信息
func (s *AuthService) GetUserByToken(tokenString string) (*model.User, error) {
	claims, err := utils.ValidateToken(tokenString)
	if err != nil {
		return nil, err
	}

	// 检查 token 是否过期
	if claims.ExpiresAt.Time.Before(time.Now()) {
		return nil, errors.New("token expired")
	}

	// 从数据库获取最新的用户信息
	user, err := s.userRepo.GetUserByID(uint(claims.UserID))
	if err != nil {
		return nil, errors.New("user not found")
	}

	// 检查用户状态
	if user.Status != "active" {
		return nil, errors.New("user account is inactive")
	}

	return user, nil
}