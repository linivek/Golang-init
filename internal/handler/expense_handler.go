package handler

import (
	"backend-app/internal/model"
	"backend-app/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// ExpenseHandler 支出处理器
type ExpenseHandler struct {
	expenseService service.ExpenseService
}

// NewExpenseHandler 创建支出处理器实例
func NewExpenseHandler(expenseService service.ExpenseService) *ExpenseHandler {
	return &ExpenseHandler{
		expenseService: expenseService,
	}
}

// CreateExpense 创建支出记录
// @Summary 创建支出记录
// @Description 创建新的支出记录
// @Tags expenses
// @Accept json
// @Produce json
// @Param expense body model.CreateExpenseRequest true "支出记录信息"
// @Success 201 {object} model.APIResponse{data=model.Expense}
// @Failure 400 {object} model.APIResponse
// @Failure 404 {object} model.APIResponse
// @Failure 500 {object} model.APIResponse
// @Router /expenses [post]
func (h *ExpenseHandler) CreateExpense(c *gin.Context) {
	var req model.CreateExpenseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "请求参数无效: "+err.Error()))
		return
	}

	expense, err := h.expenseService.CreateExpense(&req)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "项目不存在" {
			statusCode = http.StatusNotFound
		} else if err.Error() == "无效的支出类别" {
			statusCode = http.StatusBadRequest
		}
		c.JSON(statusCode, model.ErrorResponseWithCode(statusCode, "创建支出记录失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusCreated, model.SuccessResponse("支出记录创建成功", expense))
}

// GetExpense 获取支出记录详情
// @Summary 获取支出记录详情
// @Description 根据ID获取支出记录详情
// @Tags expenses
// @Produce json
// @Param id path int true "支出记录ID"
// @Success 200 {object} model.APIResponse{data=model.Expense}
// @Failure 400 {object} model.APIResponse
// @Failure 404 {object} model.APIResponse
// @Failure 500 {object} model.APIResponse
// @Router /expenses/{id} [get]
func (h *ExpenseHandler) GetExpense(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "无效的支出记录ID"))
		return
	}

	expense, err := h.expenseService.GetExpense(uint(id))
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "支出记录不存在" {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, model.ErrorResponseWithCode(statusCode, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("获取支出记录成功", expense))
}

// UpdateExpense 更新支出记录
// @Summary 更新支出记录
// @Description 更新支出记录信息
// @Tags expenses
// @Accept json
// @Produce json
// @Param id path int true "支出记录ID"
// @Param expense body model.UpdateExpenseRequest true "更新的支出记录信息"
// @Success 200 {object} model.APIResponse{data=model.Expense}
// @Failure 400 {object} model.APIResponse
// @Failure 404 {object} model.APIResponse
// @Failure 500 {object} model.APIResponse
// @Router /expenses/{id} [put]
func (h *ExpenseHandler) UpdateExpense(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "无效的支出记录ID"))
		return
	}

	var req model.UpdateExpenseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "请求参数无效: "+err.Error()))
		return
	}

	expense, err := h.expenseService.UpdateExpense(uint(id), &req)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "支出记录不存在" {
			statusCode = http.StatusNotFound
		} else if err.Error() == "无效的支出类别" {
			statusCode = http.StatusBadRequest
		}
		c.JSON(statusCode, model.ErrorResponseWithCode(statusCode, "更新支出记录失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("支出记录更新成功", expense))
}

// DeleteExpense 删除支出记录
// @Summary 删除支出记录
// @Description 删除指定的支出记录
// @Tags expenses
// @Produce json
// @Param id path int true "支出记录ID"
// @Success 200 {object} model.APIResponse
// @Failure 400 {object} model.APIResponse
// @Failure 404 {object} model.APIResponse
// @Failure 500 {object} model.APIResponse
// @Router /expenses/{id} [delete]
func (h *ExpenseHandler) DeleteExpense(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "无效的支出记录ID"))
		return
	}

	err = h.expenseService.DeleteExpense(uint(id))
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "支出记录不存在" {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, model.ErrorResponseWithCode(statusCode, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("支出记录删除成功", nil))
}

// GetExpenses 获取支出记录列表
// @Summary 获取支出记录列表
// @Description 获取支出记录列表，支持分页
// @Tags expenses
// @Produce json
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(10)
// @Success 200 {object} model.APIResponse{data=model.ExpenseListResponse}
// @Failure 500 {object} model.APIResponse
// @Router /expenses [get]
func (h *ExpenseHandler) GetExpenses(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	result, err := h.expenseService.ListExpenses(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(http.StatusInternalServerError, "获取支出记录列表失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("获取支出记录列表成功", result))
}

// SearchExpenses 搜索支出记录
// @Summary 搜索支出记录
// @Description 根据条件搜索支出记录
// @Tags expenses
// @Accept json
// @Produce json
// @Param search body model.ExpenseSearchRequest true "搜索条件"
// @Success 200 {object} model.APIResponse{data=model.ExpenseListResponse}
// @Failure 400 {object} model.APIResponse
// @Failure 500 {object} model.APIResponse
// @Router /expenses/search [post]
func (h *ExpenseHandler) SearchExpenses(c *gin.Context) {
	var req model.ExpenseSearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "请求参数无效: "+err.Error()))
		return
	}

	result, err := h.expenseService.SearchExpenses(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(http.StatusInternalServerError, "搜索支出记录失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("搜索支出记录成功", result))
}

// GetExpensesByProject 获取项目的支出记录列表
// @Summary 获取项目的支出记录列表
// @Description 获取指定项目的所有支出记录
// @Tags expenses
// @Produce json
// @Param id path int true "项目ID"
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(10)
// @Success 200 {object} model.APIResponse{data=model.ExpenseListResponse}
// @Failure 400 {object} model.APIResponse
// @Failure 404 {object} model.APIResponse
// @Failure 500 {object} model.APIResponse
// @Router /projects/{id}/expenses [get]
func (h *ExpenseHandler) GetExpensesByProject(c *gin.Context) {
	projectIDStr := c.Param("id")
	projectID, err := strconv.ParseUint(projectIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "无效的项目ID"))
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	result, err := h.expenseService.GetExpensesByProject(uint(projectID), page, pageSize)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "项目不存在" {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, model.ErrorResponseWithCode(statusCode, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("获取项目支出记录列表成功", result))
}

// GetExpenseStats 获取支出统计
// @Summary 获取支出统计
// @Description 获取支出统计信息
// @Tags expenses
// @Produce json
// @Success 200 {object} model.APIResponse{data=model.ExpenseStats}
// @Failure 500 {object} model.APIResponse
// @Router /expenses/stats [get]
func (h *ExpenseHandler) GetExpenseStats(c *gin.Context) {
	stats, err := h.expenseService.GetExpenseStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(http.StatusInternalServerError, "获取支出统计失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("获取支出统计成功", stats))
}

// GetMonthlyStats 获取月度统计
// @Summary 获取月度统计
// @Description 获取指定年份的月度支出统计
// @Tags expenses
// @Produce json
// @Param year query int false "年份" default(2024)
// @Success 200 {object} model.APIResponse{data=[]model.MonthlyExpenseStats}
// @Failure 400 {object} model.APIResponse
// @Failure 500 {object} model.APIResponse
// @Router /expenses/monthly-stats [get]
func (h *ExpenseHandler) GetMonthlyStats(c *gin.Context) {
	yearStr := c.DefaultQuery("year", strconv.Itoa(2024))
	year, err := strconv.Atoi(yearStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "无效的年份"))
		return
	}

	stats, err := h.expenseService.GetMonthlyStats(year)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(http.StatusInternalServerError, "获取月度统计失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("获取月度统计成功", stats))
}

// GetCategoryStats 获取类别统计
// @Summary 获取类别统计
// @Description 获取支出类别统计信息
// @Tags expenses
// @Produce json
// @Success 200 {object} model.APIResponse{data=map[string]model.CategoryStats}
// @Failure 500 {object} model.APIResponse
// @Router /expenses/category-stats [get]
func (h *ExpenseHandler) GetCategoryStats(c *gin.Context) {
	stats, err := h.expenseService.GetCategoryStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(http.StatusInternalServerError, "获取类别统计失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("获取类别统计成功", stats))
}

// GetSupplierStats 获取供应商统计
// @Summary 获取供应商统计
// @Description 获取供应商支出统计信息
// @Tags expenses
// @Produce json
// @Param limit query int false "返回数量限制" default(10)
// @Success 200 {object} model.APIResponse{data=[]model.SupplierStats}
// @Failure 500 {object} model.APIResponse
// @Router /expenses/supplier-stats [get]
func (h *ExpenseHandler) GetSupplierStats(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		limit = 10
	}

	stats, err := h.expenseService.GetSupplierStats(limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(http.StatusInternalServerError, "获取供应商统计失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("获取供应商统计成功", stats))
}

// GetProjectExpenseStats 获取项目支出统计
// @Summary 获取项目支出统计
// @Description 获取项目支出统计信息
// @Tags expenses
// @Produce json
// @Param limit query int false "返回数量限制" default(10)
// @Success 200 {object} model.APIResponse{data=[]model.ProjectExpenseStats}
// @Failure 500 {object} model.APIResponse
// @Router /expenses/project-stats [get]
func (h *ExpenseHandler) GetProjectExpenseStats(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		limit = 10
	}

	stats, err := h.expenseService.GetProjectExpenseStats(limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(http.StatusInternalServerError, "获取项目支出统计失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("获取项目支出统计成功", stats))
}