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

func TestEmbeddedUIRootServesIndex(t *testing.T) {
	mux := http.NewServeMux()
	(*Node)(nil).serveUI(mux)
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("embedded UI root returned status %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "UCN Node UI") {
		t.Fatalf("embedded UI index was not served: %q", rec.Body.String())
	}
}

func TestLegacyUIEntryPointsRedirectToRoot(t *testing.T) {
	mux := http.NewServeMux()
	(*Node)(nil).serveUI(mux)
	for _, target := range []string{"/ui/dashboard.html", "/ui/wallet.html"} {
		req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1"+target, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/" {
			t.Fatalf("legacy path %s: status=%d location=%q", target, rec.Code, rec.Header().Get("Location"))
		}
	}
}
