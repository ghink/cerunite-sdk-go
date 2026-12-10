package management

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// TestManagementValidation 仅保留被拒绝的授权操作中的有限域数据
func TestManagementValidation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/management/v1/clients/example" || r.Method != "PATCH" {
			t.Error("unexpected management operation")
		}

		w.WriteHeader(400)
		json.NewEncoder(w).Encode(map[string]any{"code": 400, "error_key": "field_validation", "msg": "private-rejected-value",
			"data": map[string]any{"validation": map[string]any{"field": "name", "minimum": 1, "maximum": 80, "unit": "characters", "value": "private-rejected-value"}}})
	}))
	defer server.Close()
	client, err := New(
		Config{APIOrigin: server.URL, AllowLocalHTTP: true, ClientID: managementFixtureValue("mc_", 1), ClientSecret: managementFixtureValue("mcs_", 2)},
	)

	if err != nil {
		t.Fatal(err)
	}

	client.token, client.expires = managementFixtureValue("mgt_", 3), time.Now().Add(time.Hour)
	err = client.Do(context.Background(), "PATCH", "/clients/example", map[string]string{"name": ""}, nil)
	var failure *Error

	if !errors.Is(err, sdkerrors.ErrManagementRejected) || !errors.As(err, &failure) || failure.Validation == nil ||
		failure.Validation.Field != "name" || failure.Validation.Maximum == nil || *failure.Validation.Maximum != 80 || failure.Validation.Unit != "characters" {
		t.Fatal("management configuration failure lost its category or field metadata")
	}

	raw, _ := json.Marshal(failure)

	if strings.Contains(string(raw), "private-rejected-value") || strings.Contains(err.Error(), "private-rejected-value") {
		t.Fatal("management configuration failure retained private response values")
	}
}

// TestManagementValidationBoundary 排除令牌响应、服务器错误以及不一致的资源封装
func TestManagementValidationBoundary(t *testing.T) {
	for _, item := range []struct {
		path         string
		status, code int
		key          string
	}{
		{"/management/token", 400, 400, "field_validation"}, {"/management/revoke", 400, 400, "field_validation"},
		{"/management/v1/clients/example", 500, 500, "field_validation"}, {"/management/v1/clients/example", 400, 409, "field_validation"},
		{"/management/v1/clients/example", 400, 400, "other_error"},
	} {
		raw, _ := json.Marshal(map[string]any{"code": item.code, "error_key": item.key, "data": map[string]any{"validation": map[string]any{"field": "name"}}})

		if managementRejection(item.status, item.path, raw).Validation != nil {
			t.Fatal("unrelated management rejection exposed configuration metadata")
		}
	}
}
