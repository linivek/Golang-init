package handler

import (
	"backend-app/internal/model"
	"backend-app/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler() *AuthHandler {
	return &AuthHandler{
		authService: service.NewAuthService(),
	}
}

// Login godoc
// @Summary      用户登录
// @Description  用户登录获取 JWT token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body model.LoginRequest true "登录信息"
// @Success      200 {object} model.LoginResponse "登录成功"
// @Failure      400 {object} model.ErrorResponse "请求参数错误"
// @Failure      401 {object} model.ErrorResponse "认证失败"
// @Failure      500 {object} model.ErrorResponse "服务器内部错误"
// @Router       /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{
			Error:   "Invalid request",
			Code:    http.StatusBadRequest,
			Message: err.Error(),
		})
		return
	}

	response, err := h.authService.Login(req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, model.ErrorResponse{
			Error:   "Authentication failed",
			Code:    http.StatusUnauthorized,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetProfile godoc
// @Summary      获取用户信息
// @Description  获取当前登录用户的信息
// @Tags         auth
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200 {object} model.User "用户信息"
// @Failure      401 {object} model.ErrorResponse "未授权"
// @Failure      500 {object} model.ErrorResponse "服务器内部错误"
// @Router       /auth/profile [get]
func (h *AuthHandler) GetProfile(c *gin.Context) {
	// 从中间件中获取用户信息
	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, model.ErrorResponse{
			Error:   "Unauthorized",
			Code:    http.StatusUnauthorized,
			Message: "User not found in context",
		})
		return
	}

	c.JSON(http.StatusOK, user)
}