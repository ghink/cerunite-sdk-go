package oidc

import "net/http"

// businessRoundTrip 为协议测试提供一个独立的签发方传输层
type businessRoundTrip func(*http.Request) (*http.Response, error)

// RoundTrip 提供配置的隔离 HTTP 传输响应
func (f businessRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
