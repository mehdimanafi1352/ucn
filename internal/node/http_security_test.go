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

func TestIsLoopbackRPCAddr(t *testing.T) {
	allowed := []string{"127.0.0.1:8545", "localhost:8545", "[::1]:8545", "127.0.0.2:0"}
	for _, addr := range allowed {
		if !isLoopbackRPCAddr(addr) {
			t.Errorf("%q should be accepted as loopback", addr)
		}
	}
	denied := []string{"0.0.0.0:8545", ":8545", "192.168.1.10:8545", "[::]:8545", "invalid"}
	for _, addr := range denied {
		if isLoopbackRPCAddr(addr) {
			t.Errorf("%q should not be accepted as loopback", addr)
		}
	}
}
