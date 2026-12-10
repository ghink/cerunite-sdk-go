package trustedurl

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// TestCallbackQueryContract 验证签发方的回调查询示例对应的 SDK
func TestCallbackQueryContract(t *testing.T) {
	root := os.Getenv("CERUNITE_CORE_ROOT")
	selected := root != ""
	if !selected {
		root = "../cerunite-core"
	}
	if !filepath.IsAbs(root) {
		root = filepath.Join("..", "..", root)
	}
	raw, err := os.ReadFile(filepath.Join(root, "internal/handler/testdata/callback-queries.json"))
	if !selected && errors.Is(err, os.ErrNotExist) {
		t.Skip("issuer checkout unavailable")
	}
	if err != nil {
		t.Fatal(err)
	}

	// 将每个固定的查询应用于同一个 SDK 回调
	var cases []struct {
		Query string
		Valid bool
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	for _, sample := range cases {
		_, err := Callback(fmt.Sprintf("https://app.example.test/callback%s", sample.Query), false)
		if (err == nil) != sample.Valid {
			t.Errorf("callback query mismatch for %q", sample.Query)
		}
	}
}
