package transport

import (
	"errors"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestNewClientHardening 应用默认超时时间、选定的 jar 文件以及重定向拒绝策略到副本中
func TestNewClientHardening(t *testing.T) {
	inherited, _ := cookiejar.New(nil)
	base := &http.Client{Timeout: -time.Second, Jar: inherited}
	client := NewClient(base, 10*time.Second, nil)

	if client == base || base.Jar != inherited || base.Timeout != -time.Second || base.CheckRedirect != nil {
		t.Fatal("caller transport was changed")
	}

	if client.Timeout != 10*time.Second || client.Jar != nil {
		t.Fatal("default timeout or jar selection was not applied")
	}

	if NewClient(&http.Client{Timeout: time.Minute}, 10*time.Second, inherited).Timeout != time.Minute {
		t.Fatal("caller timeout was replaced")
	}

	if created := NewClient(nil, 20*time.Second, inherited); created.Timeout != 20*time.Second || created.Jar != inherited {
		t.Fatal("default transport was not configured")
	}
}

// TestNewClientRefusesRedirects 返回重定向响应，无需联系目标资源
func TestNewClientRefusesRedirects(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("redirect was followed") }))
	defer target.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, target.URL, http.StatusFound) }))
	defer server.Close()
	response, err := NewClient(nil, time.Second, nil).Get(server.URL)

	if err != nil || response.StatusCode != http.StatusFound {
		t.Fatal("redirect response was not returned", err)
	}

	response.Body.Close()
}

type failingBody struct {
	closed bool
	cause  error
}

// Read 报告配置的传输层故障
func (b *failingBody) Read([]byte) (int, error) { return 0, b.cause }

// Close 记录该主体已被释放
func (b *failingBody) Close() error {
	b.closed = true
	return nil
}

// TestReadBodyBounds 将完整的、过大的且中断的实体分开
func TestReadBodyBounds(t *testing.T) {
	for size, oversized := range map[int]bool{0: false, 8: false, 9: true} {
		response := &http.Response{Body: io.NopCloser(strings.NewReader(strings.Repeat("x", size)))}
		body, exceeded, err := ReadBody(response, 8)

		if err != nil || exceeded != oversized || !oversized && len(body) != size || oversized && body != nil {
			t.Fatal("response bound was not applied", size)
		}
	}

	interrupted := &failingBody{cause: io.ErrUnexpectedEOF}
	_, exceeded, err := ReadBody(&http.Response{Body: interrupted}, 8)

	if !errors.Is(err, io.ErrUnexpectedEOF) || exceeded || !interrupted.closed {
		t.Fatal("interrupted body lost its cause or stayed open")
	}
}
