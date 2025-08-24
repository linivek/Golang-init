package handler

import (
	"backend-app/internal/model"
	"backend-app/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// CustomerHandler 客户处理器
type CustomerHandler struct {
	customerService service.CustomerService
}

// NewCustomerHandler 创建客户处理器实例
func NewCustomerHandler(customerService service.CustomerService) *CustomerHandler {
	return &CustomerHandler{
		customerService: customerService,
	}
}

// CreateCustomer 创建客户
// @Summary 创建客户
// @Description 创建新的客户记录
// @Tags 客户管理
// @Accept json
// @Produce json
// @Param customer body model.CustomerCreateRequest true "客户信息"
// @Success 201 {object} model.APIResponse{data=model.CustomerResponse} "创建成功"
// @Failure 400 {object} model.APIResponse "请求参数错误"
// @Failure 409 {object} model.APIResponse "客户已存在"
// @Failure 500 {object} model.APIResponse "服务器内部错误"
// @Security BearerAuth
// @Router /api/v1/customers [post]
func (h *CustomerHandler) CreateCustomer(c *gin.Context) {
	var req model.CustomerCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{
			Code:    http.StatusBadRequest,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	customer, err := h.customerService.CreateCustomer(&req)
	if err != nil {
		// 根据错误类型返回不同状态码
		if err.Error() == "该电话号码已被使用" || err.Error() == "该邮箱地址已被使用" {
			c.JSON(http.StatusConflict, model.APIResponse{
				Code:    http.StatusConflict,
				Message: err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, model.APIResponse{
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, model.APIResponse{
		Code:    http.StatusCreated,
		Message: "客户创建成功",
		Data:    customer,
	})
}

// GetCustomer 获取客户详情
// @Summary 获取客户详情
// @Description 根据ID获取客户详细信息
// @Tags 客户管理
// @Accept json
// @Produce json
// @Param id path int true "客户ID"
// @Success 200 {object} model.APIResponse{data=model.CustomerResponse} "获取成功"
// @Failure 400 {object} model.APIResponse "请求参数错误"
// @Failure 404 {object} model.APIResponse "客户不存在"
// @Failure 500 {object} model.APIResponse "服务器内部错误"
// @Security BearerAuth
// @Router /api/v1/customers/{id} [get]
func (h *CustomerHandler) GetCustomer(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{
			Code:    http.StatusBadRequest,
			Message: "无效的客户ID",
		})
		return
	}

	customer, err := h.customerService.GetCustomer(id)
	if err != nil {
		c.JSON(http.StatusNotFound, model.APIResponse{
			Code:    http.StatusNotFound,
			Message: "客户不存在",
		})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{
		Code:    http.StatusOK,
		Message: "获取客户成功",
		Data:    customer,
	})
}

// GetCustomers 获取客户列表
// @Summary 获取客户列表
// @Description 分页获取客户列表
// @Tags 客户管理
// @Accept json
// @Produce json
// @Param page query int false "页码" default(1)
// @Param limit query int false "每页数量" default(10)
// @Success 200 {object} model.APIResponse{data=model.CustomerListResponse} "获取成功"
// @Failure 500 {object} model.APIResponse "服务器内部错误"
// @Security BearerAuth
// @Router /api/v1/customers [get]
func (h *CustomerHandler) GetCustomers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	customers, err := h.customerService.GetCustomers(page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{
		Code:    http.StatusOK,
		Message: "获取客户列表成功",
		Data:    customers,
	})
}

// UpdateCustomer 更新客户
// @Summary 更新客户
// @Description 更新客户信息
// @Tags 客户管理
// @Accept json
// @Produce json
// @Param id path int true "客户ID"
// @Param customer body model.CustomerUpdateRequest true "客户信息"
// @Success 200 {object} model.APIResponse{data=model.CustomerResponse} "更新成功"
// @Failure 400 {object} model.APIResponse "请求参数错误"
// @Failure 404 {object} model.APIResponse "客户不存在"
// @Failure 409 {object} model.APIResponse "客户信息冲突"
// @Failure 500 {object} model.APIResponse "服务器内部错误"
// @Security BearerAuth
// @Router /api/v1/customers/{id} [put]
func (h *CustomerHandler) UpdateCustomer(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{
			Code:    http.StatusBadRequest,
			Message: "无效的客户ID",
		})
		return
	}

	var req model.CustomerUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{
			Code:    http.StatusBadRequest,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	customer, err := h.customerService.UpdateCustomer(id, &req)
	if err != nil {
		// 根据错误类型返回不同状态码
		if err.Error() == "该电话号码已被使用" || err.Error() == "该邮箱地址已被使用" {
			c.JSON(http.StatusConflict, model.APIResponse{
				Code:    http.StatusConflict,
				Message: err.Error(),
			})
			return
		}
		if err.Error() == "客户不存在" {
			c.JSON(http.StatusNotFound, model.APIResponse{
				Code:    http.StatusNotFound,
				Message: err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, model.APIResponse{
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{
		Code:    http.StatusOK,
		Message: "客户更新成功",
		Data:    customer,
	})
}

// DeleteCustomer 删除客户
// @Summary 删除客户
// @Description 删除指定客户
// @Tags 客户管理
// @Accept json
// @Produce json
// @Param id path int true "客户ID"
// @Success 200 {object} model.APIResponse "删除成功"
// @Failure 400 {object} model.APIResponse "请求参数错误"
// @Failure 404 {object} model.APIResponse "客户不存在"
// @Failure 500 {object} model.APIResponse "服务器内部错误"
// @Security BearerAuth
// @Router /api/v1/customers/{id} [delete]
func (h *CustomerHandler) DeleteCustomer(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{
			Code:    http.StatusBadRequest,
			Message: "无效的客户ID",
		})
		return
	}

	err = h.customerService.DeleteCustomer(id)
	if err != nil {
		if err.Error() == "客户不存在" {
			c.JSON(http.StatusNotFound, model.APIResponse{
				Code:    http.StatusNotFound,
				Message: err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, model.APIResponse{
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{
		Code:    http.StatusOK,
		Message: "客户删除成功",
	})
}

// SearchCustomers 搜索客户
// @Summary 搜索客户
// @Description 根据条件搜索客户
// @Tags 客户管理
// @Accept json
// @Produce json
// @Param name query string false "客户姓名"
// @Param phone query string false "电话号码"
// @Param email query string false "邮箱地址"
// @Param address query string false "地址"
// @Param page query int false "页码" default(1)
// @Param limit query int false "每页数量" default(10)
// @Success 200 {object} model.APIResponse{data=model.CustomerListResponse} "搜索成功"
// @Failure 500 {object} model.APIResponse "服务器内部错误"
// @Security BearerAuth
// @Router /api/v1/customers/search [get]
func (h *CustomerHandler) SearchCustomers(c *gin.Context) {
	var req model.CustomerSearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{
			Code:    http.StatusBadRequest,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	customers, err := h.customerService.SearchCustomers(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{
		Code:    http.StatusOK,
		Message: "搜索客户成功",
		Data:    customers,
	})
}

// GetCustomerStats 获取客户统计
// @Summary 获取客户统计
// @Description 获取客户统计信息
// @Tags 客户管理
// @Accept json
// @Produce json
// @Success 200 {object} model.APIResponse{data=model.CustomerStats} "获取成功"
// @Failure 500 {object} model.APIResponse "服务器内部错误"
// @Security BearerAuth
// @Router /api/v1/customers/stats [get]
func (h *CustomerHandler) GetCustomerStats(c *gin.Context) {
	stats, err := h.customerService.GetCustomerStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{
		Code:    http.StatusOK,
		Message: "获取客户统计成功",
		Data:    stats,
	})
}