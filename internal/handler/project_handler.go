package handler

import (
	"backend-app/internal/model"
	"backend-app/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// ProjectHandler 项目处理器
type ProjectHandler struct {
	projectService service.ProjectService
}

// NewProjectHandler 创建项目处理器实例
func NewProjectHandler(projectService service.ProjectService) *ProjectHandler {
	return &ProjectHandler{
		projectService: projectService,
	}
}

// CreateProject 创建项目
// @Summary 创建项目
// @Description 创建新的项目记录
// @Tags 项目管理
// @Accept json
// @Produce json
// @Param project body model.ProjectCreateRequest true "项目信息"
// @Success 201 {object} model.APIResponse{data=model.ProjectResponse} "创建成功"
// @Failure 400 {object} model.APIResponse "请求参数错误"
// @Failure 404 {object} model.APIResponse "客户不存在"
// @Failure 500 {object} model.APIResponse "服务器内部错误"
// @Security BearerAuth
// @Router /api/v1/projects [post]
func (h *ProjectHandler) CreateProject(c *gin.Context) {
	var req model.ProjectCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{
			Code:    http.StatusBadRequest,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	project, err := h.projectService.CreateProject(&req)
	if err != nil {
		// 根据错误类型返回不同状态码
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

	c.JSON(http.StatusCreated, model.APIResponse{
		Code:    http.StatusCreated,
		Message: "项目创建成功",
		Data:    project,
	})
}

// GetProject 获取项目详情
// @Summary 获取项目详情
// @Description 根据ID获取项目详细信息
// @Tags 项目管理
// @Accept json
// @Produce json
// @Param id path int true "项目ID"
// @Success 200 {object} model.APIResponse{data=model.ProjectResponse} "获取成功"
// @Failure 400 {object} model.APIResponse "请求参数错误"
// @Failure 404 {object} model.APIResponse "项目不存在"
// @Failure 500 {object} model.APIResponse "服务器内部错误"
// @Security BearerAuth
// @Router /api/v1/projects/{id} [get]
func (h *ProjectHandler) GetProject(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{
			Code:    http.StatusBadRequest,
			Message: "无效的项目ID",
		})
		return
	}

	project, err := h.projectService.GetProject(id)
	if err != nil {
		c.JSON(http.StatusNotFound, model.APIResponse{
			Code:    http.StatusNotFound,
			Message: "项目不存在",
		})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{
		Code:    http.StatusOK,
		Message: "获取项目成功",
		Data:    project,
	})
}

// GetProjects 获取项目列表
// @Summary 获取项目列表
// @Description 分页获取项目列表
// @Tags 项目管理
// @Accept json
// @Produce json
// @Param page query int false "页码" default(1)
// @Param limit query int false "每页数量" default(10)
// @Success 200 {object} model.APIResponse{data=model.ProjectListResponse} "获取成功"
// @Failure 500 {object} model.APIResponse "服务器内部错误"
// @Security BearerAuth
// @Router /api/v1/projects [get]
func (h *ProjectHandler) GetProjects(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	projects, err := h.projectService.GetProjects(page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{
		Code:    http.StatusOK,
		Message: "获取项目列表成功",
		Data:    projects,
	})
}

// UpdateProject 更新项目
// @Summary 更新项目
// @Description 更新项目信息
// @Tags 项目管理
// @Accept json
// @Produce json
// @Param id path int true "项目ID"
// @Param project body model.ProjectUpdateRequest true "项目信息"
// @Success 200 {object} model.APIResponse{data=model.ProjectResponse} "更新成功"
// @Failure 400 {object} model.APIResponse "请求参数错误"
// @Failure 404 {object} model.APIResponse "项目不存在"
// @Failure 500 {object} model.APIResponse "服务器内部错误"
// @Security BearerAuth
// @Router /api/v1/projects/{id} [put]
func (h *ProjectHandler) UpdateProject(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{
			Code:    http.StatusBadRequest,
			Message: "无效的项目ID",
		})
		return
	}

	var req model.ProjectUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{
			Code:    http.StatusBadRequest,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	project, err := h.projectService.UpdateProject(id, &req)
	if err != nil {
		if err.Error() == "项目不存在" {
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
		Message: "项目更新成功",
		Data:    project,
	})
}

// DeleteProject 删除项目
// @Summary 删除项目
// @Description 删除指定项目
// @Tags 项目管理
// @Accept json
// @Produce json
// @Param id path int true "项目ID"
// @Success 200 {object} model.APIResponse "删除成功"
// @Failure 400 {object} model.APIResponse "请求参数错误"
// @Failure 404 {object} model.APIResponse "项目不存在"
// @Failure 500 {object} model.APIResponse "服务器内部错误"
// @Security BearerAuth
// @Router /api/v1/projects/{id} [delete]
func (h *ProjectHandler) DeleteProject(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{
			Code:    http.StatusBadRequest,
			Message: "无效的项目ID",
		})
		return
	}

	err = h.projectService.DeleteProject(id)
	if err != nil {
		if err.Error() == "项目不存在" {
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
		Message: "项目删除成功",
	})
}

// SearchProjects 搜索项目
// @Summary 搜索项目
// @Description 根据条件搜索项目
// @Tags 项目管理
// @Accept json
// @Produce json
// @Param customer_id query int false "客户ID"
// @Param name query string false "项目名称"
// @Param status query string false "项目状态"
// @Param page query int false "页码" default(1)
// @Param limit query int false "每页数量" default(10)
// @Success 200 {object} model.APIResponse{data=model.ProjectListResponse} "搜索成功"
// @Failure 500 {object} model.APIResponse "服务器内部错误"
// @Security BearerAuth
// @Router /api/v1/projects/search [get]
func (h *ProjectHandler) SearchProjects(c *gin.Context) {
	var req model.ProjectSearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{
			Code:    http.StatusBadRequest,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	projects, err := h.projectService.SearchProjects(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{
		Code:    http.StatusOK,
		Message: "搜索项目成功",
		Data:    projects,
	})
}

// GetProjectStats 获取项目统计
// @Summary 获取项目统计
// @Description 获取项目统计信息
// @Tags 项目管理
// @Accept json
// @Produce json
// @Success 200 {object} model.APIResponse{data=model.ProjectStats} "获取成功"
// @Failure 500 {object} model.APIResponse "服务器内部错误"
// @Security BearerAuth
// @Router /api/v1/projects/stats [get]
func (h *ProjectHandler) GetProjectStats(c *gin.Context) {
	stats, err := h.projectService.GetProjectStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{
		Code:    http.StatusOK,
		Message: "获取项目统计成功",
		Data:    stats,
	})
}

// GetProjectsByCustomer 根据客户ID获取项目列表
// @Summary 根据客户ID获取项目列表
// @Description 获取指定客户的所有项目
// @Tags 项目管理
// @Accept json
// @Produce json
// @Param customer_id path int true "客户ID"
// @Param page query int false "页码" default(1)
// @Param limit query int false "每页数量" default(10)
// @Success 200 {object} model.APIResponse{data=model.ProjectListResponse} "获取成功"
// @Failure 400 {object} model.APIResponse "请求参数错误"
// @Failure 404 {object} model.APIResponse "客户不存在"
// @Failure 500 {object} model.APIResponse "服务器内部错误"
// @Security BearerAuth
// @Router /api/v1/customers/{customer_id}/projects [get]
func (h *ProjectHandler) GetProjectsByCustomer(c *gin.Context) {
	customerIDStr := c.Param("customer_id")
	customerID, err := strconv.Atoi(customerIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{
			Code:    http.StatusBadRequest,
			Message: "无效的客户ID",
		})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	projects, err := h.projectService.GetProjectsByCustomer(customerID, page, limit)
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
		Message: "获取客户项目列表成功",
		Data:    projects,
	})
}