package handler_test

import (
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/rkarsnk/commute2invoice/src/handler"
	"github.com/rkarsnk/commute2invoice/src/service"
)

func TestConfirmInvoiceStatementSelectionValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	invoiceService := service.NewInvoiceService(nil, nil, nil)
	router.POST("/invoices/confirm", handler.NewInvoiceHandler(invoiceService).ConfirmInvoice)

	tests := []struct {
		name              string
		includeStatements string
		attachFile        bool
		wantCode          string
	}{
		{
			name:              "checked without a PDF is rejected",
			includeStatements: "true",
			wantCode:          "INVALID_STATEMENTS",
		},
		{
			name:              "unchecked with a PDF is rejected",
			includeStatements: "false",
			attachFile:        true,
			wantCode:          "INVALID_STATEMENTS",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var body strings.Builder
			writer := multipart.NewWriter(&body)
			_ = writer.WriteField("year", "2026")
			_ = writer.WriteField("month", "9")
			_ = writer.WriteField("billingTarget", "自社")
			_ = writer.WriteField("includeStatements", test.includeStatements)
			if test.attachFile {
				file, err := writer.CreateFormFile("statements[]", "card-statement.pdf")
				if err != nil {
					t.Fatalf("create multipart file: %v", err)
				}
				if _, err := io.WriteString(file, "%PDF-1.4\nstatement"); err != nil {
					t.Fatalf("write multipart file: %v", err)
				}
			}
			if err := writer.Close(); err != nil {
				t.Fatalf("close multipart writer: %v", err)
			}

			request := httptest.NewRequest(http.MethodPost, "/invoices/confirm", strings.NewReader(body.String()))
			request.Header.Set("Content-Type", writer.FormDataContentType())
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			if response.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, response.Code, response.Body.String())
			}
			var payload struct {
				Code string `json:"code"`
			}
			if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
				t.Fatalf("decode error response: %v", err)
			}
			if payload.Code != test.wantCode {
				t.Fatalf("expected error code %q, got %q", test.wantCode, payload.Code)
			}
		})
	}
}
