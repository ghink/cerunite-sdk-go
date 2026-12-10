# Cerunite Go SDK

业务后端通过 [oidc](oidc/) 接入登录，通过 [api](api/)、[management](management/) 和 [personal](personal/) 调用对应的 API。[minibackend](minibackend/) 提供小程序业务后端，[sdkerrors](sdkerrors/) 定义调用方可识别的错误。

模块路径为 `git.ghink.net/ghink/cerunite-sdk-go`。当前使用本地检出，可用 `go.work` 或 `replace` 指向本仓库。运行 `go test -race ./...` 可验证 SDK。接入示例和两种 SDK 的能力对照见配套手册 `Cerunite-docs/sdks.md`。
