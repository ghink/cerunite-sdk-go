package validation

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// TestValidationMetadata 仅保留完整的安全字段约束，忽略无关的载荷值
func TestValidationMetadata(t *testing.T) {
	for _, input := range []string{
		`{"field":"name"}`,
		`{"field":"code_mail_templates.en.subject","minimum":1,"maximum":200,"unit":"bytes","value":"private-rejected-value"}`,
		`{"field":"access_token_seconds","minimum":6e1,"maximum":3600,"unit":"number"}`,
	} {
		result := Decode(json.RawMessage(fmt.Sprintf("{\"validation\":%s,\"body\":\"private-rejected-value\"}", input)))

		if result == nil {
			t.Fatal("valid field metadata was discarded")
		}

		raw, _ := json.Marshal(result)

		if strings.Contains(string(raw), "private-rejected-value") {
			t.Fatal("private response values entered validation metadata")
		}
	}
}

// TestInvalidValidationMetadata 丢弃格式错误的路径、不完整的范围以及不安全的数字限制
func TestInvalidValidationMetadata(t *testing.T) {
	for _, input := range []string{
		`null`, `[]`, `{}`, `{"field":""}`, `{"field":"name..secret"}`, `{"field":"https://private.example/token"}`,
		`{"field":"private\ntext"}`, `{"field":"name","minimum":0}`, `{"field":"name","minimum":null,"maximum":80,"unit":"characters"}`,
		`{"field":"name","minimum":1.5,"maximum":80,"unit":"characters"}`, `{"field":"name","minimum":100,"maximum":80,"unit":"characters"}`,
		`{"field":"name","minimum":0,"maximum":9007199254740992,"unit":"characters"}`,
		`{"field":"name","minimum":0,"maximum":80,"unit":"private-rejected-value"}`,
		fmt.Sprintf("{\"field\":\"%s\"}", strings.Repeat("a", 129)),
	} {
		if Decode(json.RawMessage(fmt.Sprintf("{\"validation\":%s}", input))) != nil {
			t.Fatal("malformed validation metadata was retained")
		}
	}
}
