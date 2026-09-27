package pdf

import (
	"bytes"
	"context"
	"testing"
)

func TestMergeAttachmentsWithoutStatementsReturnsInvoiceUnchanged(t *testing.T) {
	invoice := []byte("invoice-pdf")
	merged, err := MergeAttachments(context.Background(), invoice, nil)
	if err != nil {
		t.Fatalf("merge without statements: %v", err)
	}
	if !bytes.Equal(merged, invoice) {
		t.Fatalf("invoice changed without attachments: %q", merged)
	}
}

func TestGenerateRejectsNilPreviewBeforeInvokingRenderer(t *testing.T) {
	if _, err := Generate(context.Background(), nil); err == nil {
		t.Fatal("expected nil preview to be rejected")
	}
}
