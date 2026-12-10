package minibackend

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestMiniBackendPreservesRateLimit 验证业务端点返回的签发方重试延迟
func TestMiniBackendPreservesRateLimit(t *testing.T) {
	fixture, backend, request := businessFixture(t)
	token := request("/session", "", "{}", 200)["session_token"].(string)
	fixture.native = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "9")
		w.WriteHeader(429)
	})
	req := httptest.NewRequest("POST", "http://localhost:4005/login", strings.NewReader(`{"code":"fresh-code"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Cerunite-Mini", "1")
	req.Header.Set("Authorization", fmt.Sprintf("bEaReR  %s", token))
	response := httptest.NewRecorder()
	backend.ServeHTTP(response, req)
	if response.Code != 429 || response.Header().Get("Retry-After") != "9" {
		t.Fatal("business boundary discarded quota status", response.Code, response.Body.String())
	}
}
