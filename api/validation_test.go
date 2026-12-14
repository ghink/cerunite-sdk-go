package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestConfigurationFieldError 通过实际请求和 SDK 错误处理来保持安全边界
func TestConfigurationFieldError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(400)
		json.NewEncoder(w).Encode(map[string]any{"code": 400, "error_key": "field_validation", "msg": "private-rejected-value",
			"data": map[string]any{"body": "private-rejected-value", "validation": map[string]any{
				"field": "access_token_seconds", "minimum": 60, "maximum": 3600, "unit": "number", "value": "private-rejected-value"}}})
	}))
	defer server.Close()
	client, err := New(Config{Origin: server.URL, FrontendOrigin: "https://accounts.example", AllowLocalHTTP: true})

	if err != nil {
		t.Fatal(err)
	}

	err = client.Request(context.Background(), "PATCH", "/admin/clients/example", map[string]int{"access_token_seconds": 1}, nil)
	err = sdkerrors.WithContext(err, "application.save")
	var failure *Error

	if !errors.Is(err, sdkerrors.ErrAPIRejected) || !errors.As(err, &failure) || failure.Validation == nil ||
		failure.Validation.Field != "access_token_seconds" || failure.Validation.Minimum == nil || *failure.Validation.Minimum != 60 ||
		failure.Validation.Maximum == nil || *failure.Validation.Maximum != 3600 || failure.Validation.Unit != "number" {
		t.Fatal("configuration failure lost its schema metadata or SDK category")
	}

	raw, errJSON := json.Marshal(failure)
	var fields map[string]json.RawMessage
	if errJSON != nil || json.Unmarshal(raw, &fields) != nil || string(fields["error_key"]) != `"field_validation"` ||
		string(fields["status"]) != "400" || fields["validation"] == nil || fields["retry_after"] == nil || fields["error_code"] == nil {
		t.Fatal("the SDK error lost its JSON field names")
	}

	if strings.Contains(string(raw), "private-rejected-value") || strings.Contains(err.Error(), "private-rejected-value") {
		t.Fatal("configuration failure retained private response text")
	}
}

// TestValidationClassification 在一致的客户端错误信封之外拒绝元数据
func TestValidationClassification(t *testing.T) {
	for _, item := range []struct {
		status, code int
		key          string
	}{{500, 500, "field_validation"}, {400, 409, "field_validation"}, {400, 400, "other_error"}} {
		raw, _ := json.Marshal(map[string]any{"code": item.code, "error_key": item.key, "data": map[string]any{"validation": map[string]any{"field": "name"}}})
		err := decode(&http.Response{StatusCode: item.status}, raw, nil)
		var failure *Error

		if !errors.As(err, &failure) || failure.Validation != nil {
			t.Fatal("inconsistent envelope exposed validation metadata")
		}
	}
}
