package sdkerrors

// ErrNativeRejected 标识一个原生身份协议拒绝
var ErrNativeRejected = newFault("native identity request rejected")
