package node

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDecodeJSONBodyRejectsMalformedTrailingAndOversizedInput(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "malformed", body: `{"type":`},
		{name: "trailing value", body: `{"type":1} {}`},
		{name: "oversized", body: `{"type":1}` + strings.Repeat(" ", (1<<20)+1)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/task/submit", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()
			var dst struct {
				Type uint8 `json:"type"`
			}
			if err := decodeJSONBody(rec, req, &dst, 1<<20); err == nil {
				t.Fatal("expected JSON body to be rejected")
			}
		})
	}
}

func TestTaskSubmitRejectsMalformedJSONBeforeProcessing(t *testing.T) {
	n := &Node{}
	req := httptest.NewRequest("POST", "/task/submit", strings.NewReader(`{"type":`))
	rec := httptest.NewRecorder()
	n.handleTaskSubmit(rec, req)
	if rec.Code != 400 {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}
