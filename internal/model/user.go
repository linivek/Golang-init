package model

import (
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	ID        uint           `json:"id" gorm:"primarykey" example:"1"`
	CreatedAt time.Time      `json:"created_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt time.Time      `json:"updated_at" example:"2023-01-01T00:00:00Z"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
	
	Username string `json:"username" gorm:"uniqueIndex;not null;size:50" example:"admin"`
	Email    string `json:"email" gorm:"uniqueIndex;not null;size:100" example:"admin@example.com"`
	Password string `json:"-" gorm:"not null;size:255"` // 不在 JSON 中返回密码
	Role     string `json:"role" gorm:"not null;size:20;default:'user'" example:"admin"`
	Status   string `json:"status" gorm:"not null;size:20;default:'active'" example:"active"`
	
	// 用户资料
	FirstName string `json:"first_name" gorm:"size:50" example:"John"`
	LastName  string `json:"last_name" gorm:"size:50" example:"Doe"`
	Phone     string `json:"phone" gorm:"size:20" example:"+1234567890"`
	Avatar    string `json:"avatar" gorm:"size:255" example:"https://example.com/avatar.jpg"`
	
	// 最后登录时间
	LastLoginAt *time.Time `json:"last_login_at" example:"2023-01-01T00:00:00Z"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

// CreateUserRequest 创建用户请求
type CreateUserRequest struct {
	Username  string `json:"username" binding:"required,min=3,max=50" example:"johndoe"`
	Email     string `json:"email" binding:"required,email" example:"john@example.com"`
	Password  string `json:"password" binding:"required,min=6" example:"password123"`
	Role      string `json:"role" binding:"omitempty,oneof=admin user" example:"user"`
	FirstName string `json:"first_name" binding:"omitempty,max=50" example:"John"`
	LastName  string `json:"last_name" binding:"omitempty,max=50" example:"Doe"`
	Phone     string `json:"phone" binding:"omitempty,max=20" example:"+1234567890"`
}

// UpdateUserRequest 更新用户请求
type UpdateUserRequest struct {
	Email     string `json:"email" binding:"omitempty,email" example:"john@example.com"`
	Role      string `json:"role" binding:"omitempty,oneof=admin user" example:"user"`
	Status    string `json:"status" binding:"omitempty,oneof=active inactive" example:"active"`
	FirstName string `json:"first_name" binding:"omitempty,max=50" example:"John"`
	LastName  string `json:"last_name" binding:"omitempty,max=50" example:"Doe"`
	Phone     string `json:"phone" binding:"omitempty,max=20" example:"+1234567890"`
	Avatar    string `json:"avatar" binding:"omitempty,max=255" example:"https://example.com/avatar.jpg"`
}

// UserListResponse 用户列表响应
type UserListResponse struct {
	Users []User `json:"users"`
	Total int64  `json:"total" example:"100"`
	Page  int    `json:"page" example:"1"`
	Size  int    `json:"size" example:"10"`
}

// 常量定义
const (
	UserRoleAdmin = "admin"
	UserRoleUser  = "user"
	
	UserStatusActive   = "active"
	UserStatusInactive = "inactive"
	UserStatusBlocked  = "blocked"
)

// BeforeCreate GORM 钩子 - 创建前执行
func (u *User) BeforeCreate(tx *gorm.DB) error {
	// 标准化用户名和邮箱
	u.Username = strings.TrimSpace(strings.ToLower(u.Username))
	u.Email = strings.TrimSpace(strings.ToLower(u.Email))
	
	// 设置默认值
	if u.Role == "" {
		u.Role = UserRoleUser
	}
	if u.Status == "" {
		u.Status = UserStatusActive
	}
	
	return nil
}

// BeforeUpdate GORM 钩子 - 更新前执行
func (u *User) BeforeUpdate(tx *gorm.DB) error {
	// 标准化邮箱
	if u.Email != "" {
		u.Email = strings.TrimSpace(strings.ToLower(u.Email))
	}
	return nil
}

// HashPassword 加密密码
func (u *User) HashPassword(password string) error {
	if len(password) < 6 {
		return errors.New("password must be at least 6 characters long")
	}
	
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	
	u.Password = string(hashedPassword)
	return nil
}

// CheckPassword 验证密码
func (u *User) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
	return err == nil
}

// IsActive 检查用户是否激活
func (u *User) IsActive() bool {
	return u.Status == UserStatusActive
}

// IsAdmin 检查用户是否为管理员
func (u *User) IsAdmin() bool {
	return u.Role == UserRoleAdmin
}

// GetFullName 获取用户全名
func (u *User) GetFullName() string {
	fullName := strings.TrimSpace(u.FirstName + " " + u.LastName)
	if fullName == "" {
		return u.Username
	}
	return fullName
}

// UpdateLastLogin 更新最后登录时间
func (u *User) UpdateLastLogin() {
	now := time.Now()
	u.LastLoginAt = &now
}

// Validate 验证用户数据
func (u *User) Validate() error {
	if u.Username == "" {
		return errors.New("username is required")
	}
	if len(u.Username) < 3 || len(u.Username) > 50 {
		return errors.New("username must be between 3 and 50 characters")
	}
	if u.Email == "" {
		return errors.New("email is required")
	}
	if !strings.Contains(u.Email, "@") {
		return errors.New("invalid email format")
	}
	if u.Role != UserRoleAdmin && u.Role != UserRoleUser {
		return errors.New("invalid user role")
	}
	if u.Status != UserStatusActive && u.Status != UserStatusInactive && u.Status != UserStatusBlocked {
		return errors.New("invalid user status")
	}
	return nil
}