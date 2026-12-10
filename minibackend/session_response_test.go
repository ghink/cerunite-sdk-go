package minibackend

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/iotest"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestSessionBodyWithWrappedEOF 验证请求边界是否恰好接受一个完整的 JSON 值
func TestSessionBodyWithWrappedEOF(t *testing.T) {
	_, backend, _ := businessFixture(t)
	wrappedEOF := errors.Join(io.EOF)

	for _, tc := range []struct {
		body string
		end  error
		want int
	}{
		{"{} \t\r\n", wrappedEOF, http.StatusOK},
		{"{} {", wrappedEOF, http.StatusBadRequest},
		{"{} {}", wrappedEOF, http.StatusBadRequest},
		{fmt.Sprintf("{}%s", strings.Repeat(" ", 4094)), wrappedEOF, http.StatusOK},
		{fmt.Sprintf("{}%s", strings.Repeat(" ", 4095)), wrappedEOF, http.StatusBadRequest},
		{"{}", io.ErrUnexpectedEOF, http.StatusBadRequest},
	} {
		input := io.MultiReader(strings.NewReader(tc.body), iotest.ErrReader(tc.end))
		req := httptest.NewRequest(http.MethodPost, "http://localhost:4005/session", input)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Cerunite-Mini", "1")

		response := httptest.NewRecorder()
		backend.ServeHTTP(response, req)
		if response.Code != tc.want {
			t.Errorf("body %.16q (%d bytes) ending in %v returned %d, want %d", tc.body, len(tc.body), tc.end, response.Code, tc.want)
		}
	}
}

// admissionWriter 在响应写入开始时，观察后端是否可用
type admissionWriter struct {
	*httptest.ResponseRecorder
	backend   *Backend
	available bool
}

// WriteHeader 观察后端锁并记录响应状态
func (w *admissionWriter) WriteHeader(status int) {
	w.available = w.backend.mu.TryLock()
	if w.available {
		w.backend.mu.Unlock()
	}
	w.ResponseRecorder.WriteHeader(status)
}

// TestAdmissionWritesAfterUnlock 验证成功且响应达到满容量后，释放注册表
func TestAdmissionWritesAfterUnlock(t *testing.T) {
	_, backend, _ := businessFixture(t)
	backend.config.MaxSessions = 1
	for _, status := range []int{http.StatusOK, http.StatusServiceUnavailable} {
		request := httptest.NewRequest(http.MethodPost, "http://localhost:4005/session", strings.NewReader("{}"))
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("X-Cerunite-Mini", "1")
		writer := &admissionWriter{ResponseRecorder: httptest.NewRecorder(), backend: backend}
		backend.ServeHTTP(writer, request)
		if writer.Code != status || !writer.available {
			t.Fatal("admission response held the registry or returned an unexpected status", writer.Code)
		}
	}
}

// TestCancelledClosePreservesCause 检查关闭操作是否可以被分类，并在取消后重试
func TestCancelledClosePreservesCause(t *testing.T) {
	_, backend, request := businessFixture(t)
	request("/session", "", "{}", 200)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := backend.Close(ctx)
	if !errors.Is(err, context.Canceled) || !errors.Is(err, sdkerrors.ErrMiniBackendCloseRequiresRetry) {
		t.Fatal("shutdown lost its cancellation or retry category", err)
	}
	if err := backend.Cleanup(context.Background()); err != nil || len(backend.sessions) != 0 {
		t.Fatal("cleanup retained a live session after interrupted shutdown", err)
	}
	if err := backend.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
}
