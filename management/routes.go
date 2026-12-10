// Code generated from the API contract. DO NOT EDIT.

// 以下路由对应后端注册的管理操作

package management

// route 描述已注册的管理资源操作
type route struct {
	method string
	path   string
}

// routes 列出管理 API 路径前缀下注册的所有资源操作
var routes = []route{
	{method: "GET", path: "/clients"},
	{method: "POST", path: "/clients"},
	{method: "DELETE", path: "/clients/:id"},
	{method: "GET", path: "/clients/:id"},
	{method: "PATCH", path: "/clients/:id"},
	{method: "POST", path: "/clients/:id/rotate-secret"},
	{method: "GET", path: "/connectors"},
	{method: "GET", path: "/dynamic-clients"},
	{method: "DELETE", path: "/dynamic-clients/:id"},
	{method: "PATCH", path: "/dynamic-clients/:id"},
	{method: "GET", path: "/invitations"},
	{method: "POST", path: "/invitations"},
	{method: "DELETE", path: "/invitations/:id"},
	{method: "GET", path: "/mini-programs"},
	{method: "POST", path: "/mini-programs"},
	{method: "DELETE", path: "/mini-programs/:id"},
	{method: "POST", path: "/mini-programs/:id/activate"},
	{method: "POST", path: "/mini-programs/:id/authorize"},
	{method: "POST", path: "/mini-programs/:id/disconnect"},
	{method: "GET", path: "/users"},
	{method: "POST", path: "/users"},
	{method: "DELETE", path: "/users/:uid"},
	{method: "GET", path: "/users/:uid"},
	{method: "PATCH", path: "/users/:uid"},
	{method: "GET", path: "/users/:uid/apps"},
	{method: "DELETE", path: "/users/:uid/apps/:id"},
	{method: "DELETE", path: "/users/:uid/factors/:kind"},
	{method: "DELETE", path: "/users/:uid/factors/:kind/:id"},
	{method: "GET", path: "/users/:uid/identities"},
	{method: "DELETE", path: "/users/:uid/identities/:id"},
	{method: "POST", path: "/users/:uid/logout-all"},
	{method: "POST", path: "/users/:uid/password"},
	{method: "POST", path: "/users/:uid/password-link"},
	{method: "GET", path: "/users/:uid/sessions"},
	{method: "DELETE", path: "/users/:uid/sessions/:id"},
}
