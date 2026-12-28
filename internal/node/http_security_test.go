package node

import (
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
