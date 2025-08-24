package handler

import (
	"backend-app/internal/model"
	"backend-app/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// IncomeHandler 收入处理器
type IncomeHandler struct {
	incomeService service.IncomeService
}

// NewIncomeHandler 创建收入处理器实例
func NewIncomeHandler(incomeService service.IncomeService) *IncomeHandler {
	return &IncomeHandler{
		incomeService: incomeService,
	}
}

// CreateIncome 创建收入记录
// @Summary 创建收入记录
// @Description 创建新的收入记录（支付记录）
// @Tags incomes
// @Accept json
// @Produce json
// @Param income body model.CreateIncomeRequest true "收入记录信息"
// @Success 201 {object} model.APIResponse{data=model.Income}
// @Failure 400 {object} model.APIResponse
// @Failure 404 {object} model.APIResponse
// @Failure 500 {object} model.APIResponse
// @Router /incomes [post]
func (h *IncomeHandler) CreateIncome(c *gin.Context) {
	var req model.CreateIncomeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "请求参数无效: "+err.Error()))
		return
	}

	income, err := h.incomeService.CreateIncome(&req)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "发票不存在" {
			statusCode = http.StatusNotFound
		} else if err.Error() == "无效的支付方式" {
			statusCode = http.StatusBadRequest
		}
		c.JSON(statusCode, model.ErrorResponseWithCode(statusCode, "创建收入记录失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusCreated, model.SuccessResponse("收入记录创建成功", income))
}

// GetIncome 获取收入记录详情
// @Summary 获取收入记录详情
// @Description 根据ID获取收入记录详情
// @Tags incomes
// @Produce json
// @Param id path int true "收入记录ID"
// @Success 200 {object} model.APIResponse{data=model.Income}
// @Failure 400 {object} model.APIResponse
// @Failure 404 {object} model.APIResponse
// @Failure 500 {object} model.APIResponse
// @Router /incomes/{id} [get]
func (h *IncomeHandler) GetIncome(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "无效的收入记录ID"))
		return
	}

	income, err := h.incomeService.GetIncome(uint(id))
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "收入记录不存在" {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, model.ErrorResponseWithCode(statusCode, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("获取收入记录成功", income))
}

// UpdateIncome 更新收入记录
// @Summary 更新收入记录
// @Description 更新收入记录信息
// @Tags incomes
// @Accept json
// @Produce json
// @Param id path int true "收入记录ID"
// @Param income body model.UpdateIncomeRequest true "更新的收入记录信息"
// @Success 200 {object} model.APIResponse{data=model.Income}
// @Failure 400 {object} model.APIResponse
// @Failure 404 {object} model.APIResponse
// @Failure 500 {object} model.APIResponse
// @Router /incomes/{id} [put]
func (h *IncomeHandler) UpdateIncome(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "无效的收入记录ID"))
		return
	}

	var req model.UpdateIncomeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "请求参数无效: "+err.Error()))
		return
	}

	income, err := h.incomeService.UpdateIncome(uint(id), &req)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "收入记录不存在" {
			statusCode = http.StatusNotFound
		} else if err.Error() == "无效的支付方式" {
			statusCode = http.StatusBadRequest
		}
		c.JSON(statusCode, model.ErrorResponseWithCode(statusCode, "更新收入记录失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("收入记录更新成功", income))
}

// DeleteIncome 删除收入记录
// @Summary 删除收入记录
// @Description 删除指定的收入记录
// @Tags incomes
// @Produce json
// @Param id path int true "收入记录ID"
// @Success 200 {object} model.APIResponse
// @Failure 400 {object} model.APIResponse
// @Failure 404 {object} model.APIResponse
// @Failure 500 {object} model.APIResponse
// @Router /incomes/{id} [delete]
func (h *IncomeHandler) DeleteIncome(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "无效的收入记录ID"))
		return
	}

	err = h.incomeService.DeleteIncome(uint(id))
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "收入记录不存在" {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, model.ErrorResponseWithCode(statusCode, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("收入记录删除成功", nil))
}

// GetIncomes 获取收入记录列表
// @Summary 获取收入记录列表
// @Description 获取收入记录列表，支持分页
// @Tags incomes
// @Produce json
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(10)
// @Success 200 {object} model.APIResponse{data=model.IncomeListResponse}
// @Failure 500 {object} model.APIResponse
// @Router /incomes [get]
func (h *IncomeHandler) GetIncomes(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	result, err := h.incomeService.ListIncomes(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(http.StatusInternalServerError, "获取收入记录列表失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("获取收入记录列表成功", result))
}

// SearchIncomes 搜索收入记录
// @Summary 搜索收入记录
// @Description 根据条件搜索收入记录
// @Tags incomes
// @Accept json
// @Produce json
// @Param search body model.IncomeSearchRequest true "搜索条件"
// @Success 200 {object} model.APIResponse{data=model.IncomeListResponse}
// @Failure 400 {object} model.APIResponse
// @Failure 500 {object} model.APIResponse
// @Router /incomes/search [post]
func (h *IncomeHandler) SearchIncomes(c *gin.Context) {
	var req model.IncomeSearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "请求参数无效: "+err.Error()))
		return
	}

	result, err := h.incomeService.SearchIncomes(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(http.StatusInternalServerError, "搜索收入记录失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("搜索收入记录成功", result))
}

// GetIncomesByInvoice 获取发票的收入记录列表
// @Summary 获取发票的收入记录列表
// @Description 获取指定发票的所有收入记录
// @Tags incomes
// @Produce json
// @Param id path int true "发票ID"
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(10)
// @Success 200 {object} model.APIResponse{data=model.IncomeListResponse}
// @Failure 400 {object} model.APIResponse
// @Failure 404 {object} model.APIResponse
// @Failure 500 {object} model.APIResponse
// @Router /invoices/{id}/incomes [get]
func (h *IncomeHandler) GetIncomesByInvoice(c *gin.Context) {
	invoiceIDStr := c.Param("id")
	invoiceID, err := strconv.ParseUint(invoiceIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "无效的发票ID"))
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	result, err := h.incomeService.GetIncomesByInvoice(uint(invoiceID), page, pageSize)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "发票不存在" {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, model.ErrorResponseWithCode(statusCode, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("获取发票收入记录列表成功", result))
}

// GetIncomeStats 获取收入统计
// @Summary 获取收入统计
// @Description 获取收入统计信息
// @Tags incomes
// @Produce json
// @Success 200 {object} model.APIResponse{data=model.IncomeStats}
// @Failure 500 {object} model.APIResponse
// @Router /incomes/stats [get]
func (h *IncomeHandler) GetIncomeStats(c *gin.Context) {
	stats, err := h.incomeService.GetIncomeStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(http.StatusInternalServerError, "获取收入统计失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("获取收入统计成功", stats))
}

// GetMonthlyStats 获取月度统计
// @Summary 获取月度统计
// @Description 获取指定年份的月度收入统计
// @Tags incomes
// @Produce json
// @Param year query int false "年份" default(2024)
// @Success 200 {object} model.APIResponse{data=[]model.MonthlyIncomeStats}
// @Failure 400 {object} model.APIResponse
// @Failure 500 {object} model.APIResponse
// @Router /incomes/monthly-stats [get]
func (h *IncomeHandler) GetMonthlyStats(c *gin.Context) {
	yearStr := c.DefaultQuery("year", strconv.Itoa(2024))
	year, err := strconv.Atoi(yearStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "无效的年份"))
		return
	}

	stats, err := h.incomeService.GetMonthlyStats(year)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(http.StatusInternalServerError, "获取月度统计失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("获取月度统计成功", stats))
}