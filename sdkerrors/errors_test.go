package sdkerrors

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
)

// TestStructuredErrors 检查稳定类别、次要原因和不可改变的上下文
func TestStructuredErrors(t *testing.T) {
	first := ErrAPITransport.WithContext("request").WithResourceID("resource")
	wrapped := first.WithCause(context.Canceled)
	if !errors.Is(wrapped, ErrAPITransport) || !errors.Is(wrapped, context.Canceled) {
		t.Fatal("error chain lost")
	}
	var detail *ContextError
	var fault *Fault
	if !errors.As(wrapped, &detail) || !errors.As(wrapped, &fault) || fault != ErrAPITransport || detail.ResourceID != "resource" {
		t.Fatal("structured context lost")
	}
	if wrapped.Error() != ErrAPITransport.Error() || errors.Is(first, context.Canceled) {
		t.Fatal("unstable message or mutated context")
	}
	further := WithContext(wrapped, "retry")
	if !errors.Is(further, context.Canceled) || !errors.Is(further, ErrAPITransport) {
		t.Fatal("rewrapped chain lost")
	}
}

// TestDirectResourceContext 保留安全标识符，并省略不安全的诊断文本
func TestDirectResourceContext(t *testing.T) {
	safe := ErrAPITransport.WithResourceID("accounts.directory-1")
	contextual := WithContext(safe, "request.validate")
	var detail *ContextError
	var fault *Fault
	if !errors.As(contextual, &detail) || detail.ResourceID != "accounts.directory-1" || detail.Operation != "request.validate" {
		t.Fatal("structured context did not preserve the original resource")
	}
	if !errors.Is(contextual, ErrAPITransport) || !errors.As(contextual, &fault) || fault != ErrAPITransport {
		t.Fatal("direct resource wrapping lost its stable category")
	}

	for _, raw := range []string{"secret\n", "not an identifier", strings.Repeat("a", 129)} {
		if ErrAPITransport.WithResourceID(raw).ResourceID != "" || safe.WithResourceID(raw).ResourceID != "" ||
			ErrAPITransport.WithContext(raw).Operation != "" {
			t.Fatal("unsafe context could enter diagnostics")
		}
	}

	const metadata = "https://issuer.test/metadata?private=value"
	fingerprint := ErrAPITransport.WithResourceID(metadata).ResourceID
	if !strings.HasPrefix(fingerprint, "url_") || len(fingerprint) != 68 || strings.Contains(fingerprint, "private") ||
		safe.WithResourceID(metadata).ResourceID != fingerprint || !slices.Equal(ResourceIDs(WithResourceID(ErrAPITransport, metadata)), []string{fingerprint}) ||
		ErrAPITransport.WithContext(metadata).Operation != "" {
		t.Fatal("resource URL was lost or disclosed")
	}
}

// TestFaultRegistry 通过每个包装器检查消息的唯一性和分类
func TestFaultRegistry(t *testing.T) {
	if len(faults) == 0 {
		t.Fatal("no failure categories were registered")
	}
	seen := map[string]*Fault{}
	for _, fault := range faults {
		message := fault.Error()
		if message == "" || strings.ToLower(message) != message || strings.ContainsAny(message[len(message)-1:], ".!?") {
			t.Errorf("invalid stable message %q", message)
		}
		if previous := seen[message]; previous != nil {
			t.Errorf("duplicate stable message %q", message)
		}
		seen[message] = fault

		chains := []error{
			WithResourceID(WithContext(WithCause(fault, io.EOF), "read"), "resource"),
			WithCause(fault, WithContext(WithResourceID(io.EOF, "resource"), "read")),
			fault.WithContext("read").WithResourceID("resource").WithCause(io.EOF),
		}
		for _, chain := range chains {
			var category *Fault
			if !errors.Is(chain, fault) || !errors.Is(chain, io.EOF) || !errors.As(chain, &category) || category != fault || chain.Error() != message {
				t.Errorf("wrapper lost category or cause for %q", message)
			}
			if !slices.Equal(Operations(chain), []string{"read"}) || !slices.Equal(ResourceIDs(chain), []string{"resource"}) {
				t.Errorf("wrapper lost diagnostic identifiers for %q", message)
			}
		}
	}
}

// TestJoinedContexts 在两种连接顺序中保留外部和内部元数据
func TestJoinedContexts(t *testing.T) {
	a := WithContext(WithResourceID(ErrAPITransport, "first"), "request.send")
	b := WithResourceID(WithContext(ErrInvalidToken, "token.verify"), "second")
	for _, pair := range [][2]error{{a, b}, {b, a}} {
		joined := errors.Join(pair[0], pair[1])
		err := WithResourceID(WithContext(joined, "batch"), "group")
		operations := append([]string{"batch"}, Operations(joined)...)
		resources := append([]string{"group"}, ResourceIDs(joined)...)
		if !slices.Equal(Operations(err), operations) || !slices.Equal(ResourceIDs(err), resources) {
			t.Fatal("outer metadata hid an inner context")
		}
		if err.Error() != pair[0].Error() || !errors.Is(err, ErrAPITransport) || !errors.Is(err, ErrInvalidToken) {
			t.Fatal("joined errors lost stable classification")
		}
	}
}

// TestNilWrappers 检查包辅助函数和流畅包装器是否处理了缺失的失败情况
func TestNilWrappers(t *testing.T) {
	if WithContext(nil, "read") != nil || WithResourceID(nil, "resource") != nil || WithCause(nil, nil) != nil || WithCause(ErrAPIInput, nil) != nil {
		t.Fatal("a nil cause became a failure")
	}
	var fault *Fault
	var context *ContextError
	var rate *RateLimitError
	if fault.WithContext("read") != nil || fault.WithResourceID("resource") != nil || context.WithResourceID("resource") != nil || context.WithCause(nil) != nil {
		t.Fatal("a nil receiver became a failure")
	}
	if fault.Error() != ErrSDKFailure.Error() || context.Error() != ErrSDKFailure.Error() || !errors.Is(rate, ErrRateLimited) {
		t.Fatal("nil receiver lost its stable fallback")
	}
	for _, err := range []error{WithCause(nil, io.EOF), context.WithCause(io.EOF)} {
		if !errors.Is(err, ErrSDKFailure) || !errors.Is(err, io.EOF) || err.Error() != ErrSDKFailure.Error() {
			t.Fatal("an unclassified cause lost its category or original error")
		}
	}
}

// TestUnknownCause 检查回退类别和上下文保留情况
func TestUnknownCause(t *testing.T) {
	wrapped := WithContext(context.Canceled, "request").(*ContextError).WithResourceID("one")
	repeated := WithContext(wrapped, "retry")
	if !errors.Is(repeated, ErrSDKFailure) || !errors.Is(repeated, context.Canceled) || repeated.(*ContextError).ResourceID != "one" {
		t.Fatal("fallback category or context lost")
	}
	if WithContext(nil, "empty") != nil {
		t.Fatal("nil error became a failure")
	}
	var zero ContextError
	if zero.Error() != ErrSDKFailure.Error() || !errors.Is(&zero, ErrSDKFailure) {
		t.Fatal("zero context did not fall back to the SDK category")
	}
}
