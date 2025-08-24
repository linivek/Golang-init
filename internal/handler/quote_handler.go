package handler

import (
	"backend-app/internal/model"
	"backend-app/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// QuoteHandler 报价处理器
type QuoteHandler struct {
	quoteService service.QuoteService
}

// NewQuoteHandler 创建报价处理器实例
func NewQuoteHandler(quoteService service.QuoteService) *QuoteHandler {
	return &QuoteHandler{
		quoteService: quoteService,
	}
}

// CreateQuote 创建报价
func (h *QuoteHandler) CreateQuote(c *gin.Context) {
	var req model.CreateQuoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "请求参数无效: "+err.Error()))
		return
	}

	quote, err := h.quoteService.CreateQuote(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(http.StatusInternalServerError, "创建报价失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusCreated, model.SuccessResponse("报价创建成功", quote))
}

// GetQuote 获取报价详情
func (h *QuoteHandler) GetQuote(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "无效的报价ID"))
		return
	}

	quote, err := h.quoteService.GetQuote(uint(id))
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "报价不存在" {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, model.ErrorResponseWithCode(statusCode, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("获取报价成功", quote))
}

// GetQuoteByNumber 根据编号获取报价
func (h *QuoteHandler) GetQuoteByNumber(c *gin.Context) {
	quoteNumber := c.Param("quote_number")
	if quoteNumber == "" {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "报价编号不能为空"))
		return
	}

	quote, err := h.quoteService.GetQuoteByNumber(quoteNumber)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "报价不存在" {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, model.ErrorResponseWithCode(statusCode, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("获取报价成功", quote))
}

// UpdateQuote 更新报价
func (h *QuoteHandler) UpdateQuote(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "无效的报价ID"))
		return
	}

	var req model.UpdateQuoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "请求参数无效: "+err.Error()))
		return
	}

	quote, err := h.quoteService.UpdateQuote(uint(id), &req)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "报价不存在" {
			statusCode = http.StatusNotFound
		} else if err.Error() == "报价编号已存在" || err.Error() == "无效的报价状态" {
			statusCode = http.StatusBadRequest
		}
		c.JSON(statusCode, model.ErrorResponseWithCode(statusCode, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("报价更新成功", quote))
}

// DeleteQuote 删除报价
func (h *QuoteHandler) DeleteQuote(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "无效的报价ID"))
		return
	}

	err = h.quoteService.DeleteQuote(uint(id))
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "报价不存在" {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, model.ErrorResponseWithCode(statusCode, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("报价删除成功", nil))
}

// GetQuotes 获取报价列表
func (h *QuoteHandler) GetQuotes(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	result, err := h.quoteService.ListQuotes(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(http.StatusInternalServerError, "获取报价列表失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("获取报价列表成功", result))
}

// SearchQuotes 搜索报价
func (h *QuoteHandler) SearchQuotes(c *gin.Context) {
	var req model.QuoteSearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "请求参数无效: "+err.Error()))
		return
	}

	result, err := h.quoteService.SearchQuotes(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(http.StatusInternalServerError, "搜索报价失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("搜索报价成功", result))
}

// GetQuotesByProject 获取项目的报价列表
func (h *QuoteHandler) GetQuotesByProject(c *gin.Context) {
	projectIDStr := c.Param("id")
	projectID, err := strconv.ParseUint(projectIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "无效的项目ID"))
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	result, err := h.quoteService.GetQuotesByProject(uint(projectID), page, pageSize)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "项目不存在" {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, model.ErrorResponseWithCode(statusCode, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("获取项目报价列表成功", result))
}

// GetQuoteStats 获取报价统计
func (h *QuoteHandler) GetQuoteStats(c *gin.Context) {
	stats, err := h.quoteService.GetQuoteStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(http.StatusInternalServerError, "获取报价统计失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("获取报价统计成功", stats))
}

// UpdateQuoteStatus 更新报价状态
func (h *QuoteHandler) UpdateQuoteStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "无效的报价ID"))
		return
	}

	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "请求参数无效: "+err.Error()))
		return
	}

	err = h.quoteService.UpdateQuoteStatus(uint(id), req.Status)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "报价不存在" {
			statusCode = http.StatusNotFound
		} else if err.Error() == "无效的报价状态" {
			statusCode = http.StatusBadRequest
		}
		c.JSON(statusCode, model.ErrorResponseWithCode(statusCode, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("报价状态更新成功", nil))
}

// RecalculateQuoteTotals 重新计算报价总额
func (h *QuoteHandler) RecalculateQuoteTotals(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "无效的报价ID"))
		return
	}

	quote, err := h.quoteService.RecalculateQuoteTotals(uint(id))
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "报价不存在" {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, model.ErrorResponseWithCode(statusCode, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("报价总额重新计算成功", quote))
}