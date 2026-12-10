package sdkerrors

// ErrInvalidLogoutEvent 标识无效的会话存储注销事件输入
var ErrInvalidLogoutEvent = newFault("invalid logout event")

// ErrInvalidLogoutRequest 标识格式错误的注销协议输入
var ErrInvalidLogoutRequest = newFault("invalid logout request")

// ErrLogoutUnavailable 标识一个失败的注销依赖，但不披露其原因
var ErrLogoutUnavailable = newFault("logout temporarily unavailable")

// ErrSessionRegistryUnavailable 标识失败的应用会话存储操作
var ErrSessionRegistryUnavailable = newFault("session registry temporarily unavailable")
