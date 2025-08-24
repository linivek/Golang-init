package handler

import (
	"backend-app/internal/model"
	"backend-app/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// LineItemHandler 子项处理器
type LineItemHandler struct {
	lineItemService service.LineItemService
}

// NewLineItemHandler 创建子项处理器实例
func NewLineItemHandler(lineItemService service.LineItemService) *LineItemHandler {
	return &LineItemHandler{
		lineItemService: lineItemService,
	}
}

// CreateLineItem 创建子项
// @Summary 创建子项
// @Description 创建新的项目子项记录
// @Tags 子项管理
// @Accept json
// @Produce json
// @Param lineitem body model.LineItemCreateRequest true "子项信息"
// @Success 201 {object} model.APIResponse{data=model.LineItemResponse} "创建成功"
// @Failure 400 {object} model.APIResponse "请求参数错误"
// @Failure 404 {object} model.APIResponse "项目不存在"
// @Failure 500 {object} model.APIResponse "服务器内部错误"
// @Security BearerAuth
// @Router /api/v1/line-items [post]
func (h *LineItemHandler) CreateLineItem(c *gin.Context) {
	var req model.LineItemCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{
			Code:    http.StatusBadRequest,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	lineItem, err := h.lineItemService.CreateLineItem(&req)
	if err != nil {
		// 根据错误类型返回不同状态码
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

	c.JSON(http.StatusCreated, model.APIResponse{
		Code:    http.StatusCreated,
		Message: "子项创建成功",
		Data:    lineItem,
	})
}

// GetLineItem 获取子项详情
// @Summary 获取子项详情
// @Description 根据ID获取子项详细信息
// @Tags 子项管理
// @Accept json
// @Produce json
// @Param id path int true "子项ID"
// @Success 200 {object} model.APIResponse{data=model.LineItemResponse} "获取成功"
// @Failure 400 {object} model.APIResponse "请求参数错误"
// @Failure 404 {object} model.APIResponse "子项不存在"
// @Failure 500 {object} model.APIResponse "服务器内部错误"
// @Security BearerAuth
// @Router /api/v1/line-items/{id} [get]
func (h *LineItemHandler) GetLineItem(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{
			Code:    http.StatusBadRequest,
			Message: "无效的子项ID",
		})
		return
	}

	lineItem, err := h.lineItemService.GetLineItem(id)
	if err != nil {
		c.JSON(http.StatusNotFound, model.APIResponse{
			Code:    http.StatusNotFound,
			Message: "子项不存在",
		})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{
		Code:    http.StatusOK,
		Message: "获取子项成功",
		Data:    lineItem,
	})
}

// GetLineItems 获取子项列表
// @Summary 获取子项列表
// @Description 分页获取子项列表
// @Tags 子项管理
// @Accept json
// @Produce json
// @Param page query int false "页码" default(1)
// @Param limit query int false "每页数量" default(10)
// @Success 200 {object} model.APIResponse{data=model.LineItemListResponse} "获取成功"
// @Failure 500 {object} model.APIResponse "服务器内部错误"
// @Security BearerAuth
// @Router /api/v1/line-items [get]
func (h *LineItemHandler) GetLineItems(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	lineItems, err := h.lineItemService.GetLineItems(page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{
		Code:    http.StatusOK,
		Message: "获取子项列表成功",
		Data:    lineItems,
	})
}

// UpdateLineItem 更新子项
// @Summary 更新子项
// @Description 更新子项信息
// @Tags 子项管理
// @Accept json
// @Produce json
// @Param id path int true "子项ID"
// @Param lineitem body model.LineItemUpdateRequest true "子项信息"
// @Success 200 {object} model.APIResponse{data=model.LineItemResponse} "更新成功"
// @Failure 400 {object} model.APIResponse "请求参数错误"
// @Failure 404 {object} model.APIResponse "子项不存在"
// @Failure 500 {object} model.APIResponse "服务器内部错误"
// @Security BearerAuth
// @Router /api/v1/line-items/{id} [put]
func (h *LineItemHandler) UpdateLineItem(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{
			Code:    http.StatusBadRequest,
			Message: "无效的子项ID",
		})
		return
	}

	var req model.LineItemUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{
			Code:    http.StatusBadRequest,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	lineItem, err := h.lineItemService.UpdateLineItem(id, &req)
	if err != nil {
		if err.Error() == "子项不存在" {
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
		Message: "子项更新成功",
		Data:    lineItem,
	})
}

// DeleteLineItem 删除子项
// @Summary 删除子项
// @Description 删除指定子项
// @Tags 子项管理
// @Accept json
// @Produce json
// @Param id path int true "子项ID"
// @Success 200 {object} model.APIResponse "删除成功"
// @Failure 400 {object} model.APIResponse "请求参数错误"
// @Failure 404 {object} model.APIResponse "子项不存在"
// @Failure 500 {object} model.APIResponse "服务器内部错误"
// @Security BearerAuth
// @Router /api/v1/line-items/{id} [delete]
func (h *LineItemHandler) DeleteLineItem(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{
			Code:    http.StatusBadRequest,
			Message: "无效的子项ID",
		})
		return
	}

	err = h.lineItemService.DeleteLineItem(id)
	if err != nil {
		if err.Error() == "子项不存在" {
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
		Message: "子项删除成功",
	})
}

// SearchLineItems 搜索子项
// @Summary 搜索子项
// @Description 根据条件搜索子项
// @Tags 子项管理
// @Accept json
// @Produce json
// @Param project_id query int false "项目ID"
// @Param description query string false "子项描述"
// @Param category query string false "子项分类"
// @Param page query int false "页码" default(1)
// @Param limit query int false "每页数量" default(10)
// @Success 200 {object} model.APIResponse{data=model.LineItemListResponse} "搜索成功"
// @Failure 500 {object} model.APIResponse "服务器内部错误"
// @Security BearerAuth
// @Router /api/v1/line-items/search [get]
func (h *LineItemHandler) SearchLineItems(c *gin.Context) {
	var req model.LineItemSearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{
			Code:    http.StatusBadRequest,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	lineItems, err := h.lineItemService.SearchLineItems(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{
			Code:    http.StatusInternalServerError,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{
		Code:    http.StatusOK,
		Message: "搜索子项成功",
		Data:    lineItems,
	})
}

// GetLineItemsByProject 根据项目ID获取子项列表
// @Summary 根据项目ID获取子项列表
// @Description 获取指定项目的所有子项
// @Tags 子项管理
// @Accept json
// @Produce json
// @Param project_id path int true "项目ID"
// @Param page query int false "页码" default(1)
// @Param limit query int false "每页数量" default(10)
// @Success 200 {object} model.APIResponse{data=model.LineItemListResponse} "获取成功"
// @Failure 400 {object} model.APIResponse "请求参数错误"
// @Failure 404 {object} model.APIResponse "项目不存在"
// @Failure 500 {object} model.APIResponse "服务器内部错误"
// @Security BearerAuth
// @Router /api/v1/projects/{project_id}/line-items [get]
func (h *LineItemHandler) GetLineItemsByProject(c *gin.Context) {
	projectIDStr := c.Param("project_id")
	projectID, err := strconv.Atoi(projectIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{
			Code:    http.StatusBadRequest,
			Message: "无效的项目ID",
		})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	lineItems, err := h.lineItemService.GetLineItemsByProject(projectID, page, limit)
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
		Message: "获取项目子项列表成功",
		Data:    lineItems,
	})
}