package sdkerrors

// ErrTokenRecoveryBusy 正在进行的恢复操作
var ErrTokenRecoveryBusy = newFault("token recovery busy")

// ErrTokenRecoveryClosed 标识被丢弃、发布或撤销的恢复凭据
var ErrTokenRecoveryClosed = newFault("token recovery closed")
