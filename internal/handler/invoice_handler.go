package handler

import (
	"backend-app/internal/model"
	"backend-app/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// InvoiceHandler 发票处理器
type InvoiceHandler struct {
	invoiceService service.InvoiceService
}

// NewInvoiceHandler 创建发票处理器实例
func NewInvoiceHandler(invoiceService service.InvoiceService) *InvoiceHandler {
	return &InvoiceHandler{
		invoiceService: invoiceService,
	}
}

// CreateInvoice 创建发票
// @Summary 创建发票
// @Description 创建新的发票
// @Tags invoices
// @Accept json
// @Produce json
// @Param invoice body model.CreateInvoiceRequest true "发票信息"
// @Success 201 {object} model.APIResponse{data=model.Invoice}
// @Failure 400 {object} model.APIResponse
// @Failure 500 {object} model.APIResponse
// @Router /invoices [post]
func (h *InvoiceHandler) CreateInvoice(c *gin.Context) {
	var req model.CreateInvoiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "请求参数无效: "+err.Error()))
		return
	}

	invoice, err := h.invoiceService.CreateInvoice(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(http.StatusInternalServerError, "创建发票失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusCreated, model.SuccessResponse("发票创建成功", invoice))
}

// CreateInvoiceFromQuote 从报价创建发票
// @Summary 从报价创建发票
// @Description 基于已接受的报价自动创建发票
// @Tags invoices
// @Produce json
// @Param id path int true "报价ID"
// @Success 201 {object} model.APIResponse{data=model.Invoice}
// @Failure 400 {object} model.APIResponse
// @Failure 404 {object} model.APIResponse
// @Failure 500 {object} model.APIResponse
// @Router /quotes/{id}/create-invoice [post]
func (h *InvoiceHandler) CreateInvoiceFromQuote(c *gin.Context) {
	quoteIDStr := c.Param("id")
	quoteID, err := strconv.ParseUint(quoteIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "无效的报价ID"))
		return
	}

	invoice, err := h.invoiceService.CreateInvoiceFromQuote(uint(quoteID))
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "报价不存在" {
			statusCode = http.StatusNotFound
		} else if err.Error() == "只能为已接受的报价创建发票" {
			statusCode = http.StatusBadRequest
		}
		c.JSON(statusCode, model.ErrorResponseWithCode(statusCode, err.Error()))
		return
	}

	c.JSON(http.StatusCreated, model.SuccessResponse("发票创建成功", invoice))
}

// GetInvoice 获取发票详情
// @Summary 获取发票详情
// @Description 根据ID获取发票详情
// @Tags invoices
// @Produce json
// @Param id path int true "发票ID"
// @Success 200 {object} model.APIResponse{data=model.Invoice}
// @Failure 400 {object} model.APIResponse
// @Failure 404 {object} model.APIResponse
// @Failure 500 {object} model.APIResponse
// @Router /invoices/{id} [get]
func (h *InvoiceHandler) GetInvoice(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "无效的发票ID"))
		return
	}

	invoice, err := h.invoiceService.GetInvoice(uint(id))
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "发票不存在" {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, model.ErrorResponseWithCode(statusCode, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("获取发票成功", invoice))
}

// GetInvoiceByNumber 根据编号获取发票
// @Summary 根据编号获取发票
// @Description 根据发票编号获取发票详情
// @Tags invoices
// @Produce json
// @Param invoice_number path string true "发票编号"
// @Success 200 {object} model.APIResponse{data=model.Invoice}
// @Failure 400 {object} model.APIResponse
// @Failure 404 {object} model.APIResponse
// @Failure 500 {object} model.APIResponse
// @Router /invoices/number/{invoice_number} [get]
func (h *InvoiceHandler) GetInvoiceByNumber(c *gin.Context) {
	invoiceNumber := c.Param("invoice_number")
	if invoiceNumber == "" {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "发票编号不能为空"))
		return
	}

	invoice, err := h.invoiceService.GetInvoiceByNumber(invoiceNumber)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "发票不存在" {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, model.ErrorResponseWithCode(statusCode, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("获取发票成功", invoice))
}

// UpdateInvoice 更新发票
// @Summary 更新发票
// @Description 更新发票信息
// @Tags invoices
// @Accept json
// @Produce json
// @Param id path int true "发票ID"
// @Param invoice body model.UpdateInvoiceRequest true "更新的发票信息"
// @Success 200 {object} model.APIResponse{data=model.Invoice}
// @Failure 400 {object} model.APIResponse
// @Failure 404 {object} model.APIResponse
// @Failure 500 {object} model.APIResponse
// @Router /invoices/{id} [put]
func (h *InvoiceHandler) UpdateInvoice(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "无效的发票ID"))
		return
	}

	var req model.UpdateInvoiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "请求参数无效: "+err.Error()))
		return
	}

	invoice, err := h.invoiceService.UpdateInvoice(uint(id), &req)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "发票不存在" {
			statusCode = http.StatusNotFound
		} else if err.Error() == "发票编号已存在" {
			statusCode = http.StatusBadRequest
		}
		c.JSON(statusCode, model.ErrorResponseWithCode(statusCode, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("发票更新成功", invoice))
}

// DeleteInvoice 删除发票
// @Summary 删除发票
// @Description 删除指定的发票
// @Tags invoices
// @Produce json
// @Param id path int true "发票ID"
// @Success 200 {object} model.APIResponse
// @Failure 400 {object} model.APIResponse
// @Failure 404 {object} model.APIResponse
// @Failure 500 {object} model.APIResponse
// @Router /invoices/{id} [delete]
func (h *InvoiceHandler) DeleteInvoice(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "无效的发票ID"))
		return
	}

	err = h.invoiceService.DeleteInvoice(uint(id))
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "发票不存在" {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, model.ErrorResponseWithCode(statusCode, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("发票删除成功", nil))
}

// GetInvoices 获取发票列表
// @Summary 获取发票列表
// @Description 获取发票列表，支持分页
// @Tags invoices
// @Produce json
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(10)
// @Success 200 {object} model.APIResponse{data=model.InvoiceListResponse}
// @Failure 500 {object} model.APIResponse
// @Router /invoices [get]
func (h *InvoiceHandler) GetInvoices(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	result, err := h.invoiceService.ListInvoices(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(http.StatusInternalServerError, "获取发票列表失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("获取发票列表成功", result))
}

// SearchInvoices 搜索发票
// @Summary 搜索发票
// @Description 根据条件搜索发票
// @Tags invoices
// @Accept json
// @Produce json
// @Param search body model.InvoiceSearchRequest true "搜索条件"
// @Success 200 {object} model.APIResponse{data=model.InvoiceListResponse}
// @Failure 400 {object} model.APIResponse
// @Failure 500 {object} model.APIResponse
// @Router /invoices/search [post]
func (h *InvoiceHandler) SearchInvoices(c *gin.Context) {
	var req model.InvoiceSearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "请求参数无效: "+err.Error()))
		return
	}

	result, err := h.invoiceService.SearchInvoices(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(http.StatusInternalServerError, "搜索发票失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("搜索发票成功", result))
}

// GetInvoicesByQuote 获取报价的发票列表
// @Summary 获取报价的发票列表
// @Description 获取指定报价的所有发票
// @Tags invoices
// @Produce json
// @Param id path int true "报价ID"
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(10)
// @Success 200 {object} model.APIResponse{data=model.InvoiceListResponse}
// @Failure 400 {object} model.APIResponse
// @Failure 404 {object} model.APIResponse
// @Failure 500 {object} model.APIResponse
// @Router /quotes/{id}/invoices [get]
func (h *InvoiceHandler) GetInvoicesByQuote(c *gin.Context) {
	quoteIDStr := c.Param("id")
	quoteID, err := strconv.ParseUint(quoteIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "无效的报价ID"))
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	result, err := h.invoiceService.GetInvoicesByQuote(uint(quoteID), page, pageSize)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "报价不存在" {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, model.ErrorResponseWithCode(statusCode, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("获取报价发票列表成功", result))
}

// GetInvoiceStats 获取发票统计
// @Summary 获取发票统计
// @Description 获取发票统计信息
// @Tags invoices
// @Produce json
// @Success 200 {object} model.APIResponse{data=model.InvoiceStats}
// @Failure 500 {object} model.APIResponse
// @Router /invoices/stats [get]
func (h *InvoiceHandler) GetInvoiceStats(c *gin.Context) {
	stats, err := h.invoiceService.GetInvoiceStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(http.StatusInternalServerError, "获取发票统计失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("获取发票统计成功", stats))
}

// UpdateInvoiceStatus 更新发票状态
// @Summary 更新发票状态
// @Description 更新发票的状态
// @Tags invoices
// @Accept json
// @Produce json
// @Param id path int true "发票ID"
// @Param status body object{status=string} true "新状态"
// @Success 200 {object} model.APIResponse
// @Failure 400 {object} model.APIResponse
// @Failure 404 {object} model.APIResponse
// @Failure 500 {object} model.APIResponse
// @Router /invoices/{id}/status [put]
func (h *InvoiceHandler) UpdateInvoiceStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "无效的发票ID"))
		return
	}

	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "请求参数无效: "+err.Error()))
		return
	}

	err = h.invoiceService.UpdateInvoiceStatus(uint(id), req.Status)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "发票不存在" {
			statusCode = http.StatusNotFound
		} else if err.Error() == "无效的发票状态" {
			statusCode = http.StatusBadRequest
		}
		c.JSON(statusCode, model.ErrorResponseWithCode(statusCode, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("发票状态更新成功", nil))
}

// RecalculatePaidAmount 重新计算已支付金额
// @Summary 重新计算已支付金额
// @Description 基于关联的收入记录重新计算发票的已支付金额
// @Tags invoices
// @Produce json
// @Param id path int true "发票ID"
// @Success 200 {object} model.APIResponse{data=model.Invoice}
// @Failure 400 {object} model.APIResponse
// @Failure 404 {object} model.APIResponse
// @Failure 500 {object} model.APIResponse
// @Router /invoices/{id}/recalculate [post]
func (h *InvoiceHandler) RecalculatePaidAmount(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponseWithCode(http.StatusBadRequest, "无效的发票ID"))
		return
	}

	invoice, err := h.invoiceService.RecalculatePaidAmount(uint(id))
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err.Error() == "发票不存在" {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, model.ErrorResponseWithCode(statusCode, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("重新计算支付金额成功", invoice))
}

// UpdateOverdueInvoices 更新逾期发票状态
// @Summary 更新逾期发票状态
// @Description 批量更新逾期发票的状态
// @Tags invoices
// @Produce json
// @Success 200 {object} model.APIResponse
// @Failure 500 {object} model.APIResponse
// @Router /invoices/update-overdue [post]
func (h *InvoiceHandler) UpdateOverdueInvoices(c *gin.Context) {
	err := h.invoiceService.UpdateOverdueInvoices()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponseWithCode(http.StatusInternalServerError, "更新逾期发票状态失败: "+err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse("更新逾期发票状态成功", nil))
}