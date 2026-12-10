package api

import (
	"fmt"
	"net/url"

	"git.ghink.net/ghink/cerunite-sdk-go/sdkerrors"
)

// setQuery 在协议名称下添加提供的查询字段
func setQuery[T string | int64 | bool](values url.Values, name string, field *T) {
	if field != nil {
		values.Set(name, fmt.Sprint(*field))
	}
}

// validateOperationQuery 验证已注册操作的密钥和所需值
func validateOperationQuery(operation Operation, query url.Values) error {
	rules := operationQueryRules[operation]
	for key, values := range query {
		if _, allowed := rules[key]; !allowed || len(values) != 1 {
			return sdkerrors.ErrAPIInput.WithContext("query").WithResourceID(string(operation))
		}
	}

	// 先排除未知或重复的查询参数，再确认这个操作的必填项已经提供
	for key, required := range rules {
		if required && query.Get(key) == "" {
			return sdkerrors.ErrAPIInput.WithContext("query").WithResourceID(string(operation))
		}
	}
	return nil
}
