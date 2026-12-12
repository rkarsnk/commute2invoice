package handler

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/rkarsnk/commute2invoice/src/models"
	"github.com/rkarsnk/commute2invoice/src/service"
)

const maxInvoiceUploadBytes = 50 << 20

// defaultBillingTarget は、請求書プレビューで精算先が未指定の場合に用いる精算先です。
const defaultBillingTarget = "客先"

// billingTargetOrDefault は、精算先が未指定（空文字）の場合にデフォルトの精算先を返します。
func billingTargetOrDefault(billingTarget string) string {
	if billingTarget == "" {
		return defaultBillingTarget
	}
	return billingTarget
}

// InvoiceHandler は、請求書に関する HTTP エンドポイントを処理します。
type InvoiceHandler struct {
	service *service.InvoiceService
}

// NewInvoiceHandler は、InvoiceHandler のコンストラクタです。
func NewInvoiceHandler(svc *service.InvoiceService) *InvoiceHandler {
	return &InvoiceHandler{service: svc}
}

// GetInvoicePreview は、請求書のプレビューを取得するエンドポイント。
// GET /invoices/preview
func (h *InvoiceHandler) GetInvoicePreview(c *gin.Context) {
	yearStr := c.Query("year")
	monthStr := c.Query("month")
	billingTarget := billingTargetOrDefault(c.Query("billing_target"))

	if yearStr == "" || monthStr == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "year, month query parameters are required",
			Code:  "MISSING_PARAM",
		})
		return
	}

	year, err := strconv.Atoi(yearStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "Invalid year format",
			Code:  "INVALID_PARAM",
		})
		return
	}

	month, err := strconv.Atoi(monthStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "Invalid month format",
			Code:  "INVALID_PARAM",
		})
		return
	}

	preview, err := h.service.GetInvoicePreview(c.Request.Context(), year, month, billingTarget)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: err.Error(),
			Code:  "PREVIEW_FAILED",
		})
		return
	}

	c.JSON(http.StatusOK, preview)
}

// ConfirmInvoice は、請求書を確定するエンドポイント。
// POST /invoices/confirm
func (h *InvoiceHandler) ConfirmInvoice(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxInvoiceUploadBytes)
	if err := c.Request.ParseMultipartForm(8 << 20); err != nil {
		if c.Request.MultipartForm != nil {
			_ = c.Request.MultipartForm.RemoveAll()
		}
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "Invalid multipart request",
			Code:  "INVALID_REQUEST",
		})
		return
	}
	if c.Request.MultipartForm != nil {
		defer c.Request.MultipartForm.RemoveAll()
	}

	year, err := strconv.Atoi(c.PostForm("year"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Invalid year format", Code: "INVALID_PARAM"})
		return
	}
	month, err := strconv.Atoi(c.PostForm("month"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Invalid month format", Code: "INVALID_PARAM"})
		return
	}
	billingTarget := c.PostForm("billingTarget")
	if billingTarget == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "billingTarget is required", Code: "MISSING_PARAM"})
		return
	}
	includeStatements, err := strconv.ParseBool(c.PostForm("includeStatements"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "includeStatements must be true or false", Code: "INVALID_PARAM"})
		return
	}

	var statementPDFs [][]byte
	if c.Request.MultipartForm != nil {
		for _, field := range []string{"statements[]", "statements"} {
			for _, header := range c.Request.MultipartForm.File[field] {
				file, err := header.Open()
				if err != nil {
					c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Could not read statement PDF", Code: "INVALID_FILE"})
					return
				}
				contents, readErr := io.ReadAll(file)
				closeErr := file.Close()
				if readErr != nil || closeErr != nil {
					c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Could not read statement PDF", Code: "INVALID_FILE"})
					return
				}
				headerLength := len(contents)
				if headerLength > 1024 {
					headerLength = 1024
				}
				if !bytes.Contains(contents[:headerLength], []byte("%PDF-")) {
					c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Statement file is not a PDF", Code: "INVALID_FILE"})
					return
				}
				statementPDFs = append(statementPDFs, contents)
			}
		}
	}

	if includeStatements != (len(statementPDFs) > 0) {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "Attach at least one PDF when enabled, and no files when disabled",
			Code:  "INVALID_STATEMENTS",
		})
		return
	}

	id, generatedAt, err := h.service.ConfirmInvoice(c.Request.Context(), year, month, billingTarget, statementPDFs)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: err.Error(),
			Code:  "CONFIRM_FAILED",
		})
		return
	}

	c.JSON(http.StatusOK, models.ConfirmInvoiceResponse{
		ID:          id,
		ConfirmedAt: generatedAt,
		PDFURL:      fmt.Sprintf("/invoices/%d/%d/%s/pdf", year, month, billingTarget),
	})
}

// GetInvoicePDF は、確定済み請求書の PDF をダウンロードするエンドポイント。
// GET /invoices/:year/:month/:billing_target/pdf
func (h *InvoiceHandler) GetInvoicePDF(c *gin.Context) {
	yearStr := c.Param("year")
	monthStr := c.Param("month")
	billingTarget := c.Param("billing_target")

	year, err := strconv.Atoi(yearStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "Invalid year format",
			Code:  "INVALID_PARAM",
		})
		return
	}

	month, err := strconv.Atoi(monthStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "Invalid month format",
			Code:  "INVALID_PARAM",
		})
		return
	}

	pdf, err := h.service.GetInvoicePDF(c.Request.Context(), year, month, billingTarget)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error: err.Error(),
			Code:  "NOT_FOUND",
		})
		return
	}

	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", "attachment; filename=\"invoice.pdf\"")
	c.Data(http.StatusOK, "application/pdf", pdf)
}
