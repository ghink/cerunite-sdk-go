package minibackend

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// addressBootstrap 发送一个匿名请求，包含受控制的直接地址和转发地址
func addressBootstrap(t *testing.T, backend *Backend, peer, forwarded string, want int) {
	t.Helper()
	request := httptest.NewRequest("POST", "http://localhost:4005/session", strings.NewReader("{}"))
	request.RemoteAddr = peer
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Cerunite-Mini", "1")
	request.Header.Set("X-Forwarded-For", forwarded)
	response := httptest.NewRecorder()
	backend.ServeHTTP(response, request)
	if response.Code != want {
		t.Fatal("unexpected bootstrap address result", response.Code, want)
	}
}

// TestBootstrapIgnoresUntrustedForwarding 将默认配额绑定到直接连接的对端
func TestBootstrapIgnoresUntrustedForwarding(t *testing.T) {
	_, backend, _ := businessFixture(t)
	for range 20 {
		addressBootstrap(t, backend, "192.0.2.1:1000", "198.51.100.1", 200)
	}
	addressBootstrap(t, backend, "192.0.2.1:2000", "198.51.100.2", 429)
	addressBootstrap(t, backend, "192.0.2.2:2000", "198.51.100.1", 200)
}

// TestBootstrapSupportsTrustedAddressResolver 仅在应用信任验证后隔离代理客户端
func TestBootstrapSupportsTrustedAddressResolver(t *testing.T) {
	_, backend, _ := businessFixture(t)
	config := backend.config
	calls := 0
	config.ClientAddress = func(request *http.Request) string {
		calls++
		if !backend.mu.TryLock() {
			t.Error("address resolver ran under the backend lock")
		} else {
			backend.mu.Unlock()
		}
		if request.RemoteAddr == "127.0.0.1:9000" {
			return request.Header.Get("X-Forwarded-For")
		}
		return directClientAddress(request)
	}
	var err error
	backend, err = New(config)
	if err != nil {
		t.Fatal(err)
	}

	// 两个位于可信对等体后面的客户端各自获得一个独立的配额
	for range 20 {
		addressBootstrap(t, backend, "127.0.0.1:9000", "198.51.100.1", 200)
		addressBootstrap(t, backend, "127.0.0.1:9000", "198.51.100.2", 200)
	}
	addressBootstrap(t, backend, "127.0.0.1:9000", "198.51.100.1", 429)
	addressBootstrap(t, backend, "127.0.0.1:9000", "198.51.100.2", 429)
	for range 20 {
		addressBootstrap(t, backend, "192.0.2.1:9000", "198.51.100.3", 200)
	}
	addressBootstrap(t, backend, "192.0.2.1:9000", "198.51.100.4", 429)
	if calls != 63 || len(backend.limits) != 3 {
		t.Fatal("resolver or quota ownership was bypassed")
	}
}

// TestBootstrapCanonicalisesAddresses 防止映射的地址变体绕过配额
func TestBootstrapCanonicalisesAddresses(t *testing.T) {
	_, backend, _ := businessFixture(t)
	for range 20 {
		addressBootstrap(t, backend, "[::ffff:192.0.2.1]:1000", "", 200)
	}
	addressBootstrap(t, backend, "192.0.2.1:1001", "", 429)
	for _, value := range []string{"", "PRIVATE-invalid", "192.0.2.1, 192.0.2.2", "fe80::1%PRIVATE-zone", strings.Repeat("a", 257)} {
		backend.config.ClientAddress = func(*http.Request) string { return value }
		addressBootstrap(t, backend, "192.0.2.2:1000", "", 400)
	}
	if len(backend.sessions) != 20 || len(backend.limits) != 1 {
		t.Fatal("invalid resolver output reserved session capacity")
	}
}
