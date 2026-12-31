package node

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDecodeJSONBodyRejectsTrailingValue(t *testing.T) {
	req := httptest.NewRequest("POST", "/tx", strings.NewReader("{\"ok\":true} {\"admin\":true}"))
	rec := httptest.NewRecorder()
	var dst struct {
		OK bool `json:"ok"`
	}
	if err := decodeJSONBody(rec, req, &dst, 1024); err == nil {
		t.Fatal("expected trailing JSON value to be rejected")
	}
}

func TestDecodeJSONBodyEnforcesLimit(t *testing.T) {
	req := httptest.NewRequest("POST", "/tx", strings.NewReader("{\"payload\":\""+strings.Repeat("x", 128)+"\"}"))
	rec := httptest.NewRecorder()
	var dst map[string]any
	if err := decodeJSONBody(rec, req, &dst, 32); err == nil {
		t.Fatal("expected oversized request body to be rejected")
	}
}

func TestDecodeJSONBodyAcceptsSingleValue(t *testing.T) {
	req := httptest.NewRequest("POST", "/tx", strings.NewReader("{\"ok\":true}"))
	rec := httptest.NewRecorder()
	var dst struct {
		OK bool `json:"ok"`
	}
	if err := decodeJSONBody(rec, req, &dst, 1024); err != nil {
		t.Fatalf("valid JSON rejected: %v", err)
	}
	if !dst.OK {
		t.Fatal("decoded value was not populated")
	}
}

func TestCORSMiddlewareAllowsSameOrigin(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	handler := corsMiddleware(next)
	req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8545/api/wallet/send", nil)
	req.Header.Set("Origin", "http://127.0.0.1:8545")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("same-origin request rejected: status=%d body=%q", rec.Code, rec.Body.String())
	}
}

func TestCORSMiddlewareRejectsForeignOrigin(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	handler := corsMiddleware(next)
	req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8545/api/wallet/send", nil)
	req.Header.Set("Origin", "http://attacker.example")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("foreign origin was not rejected: status=%d", rec.Code)
	}
}
