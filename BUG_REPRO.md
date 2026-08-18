# Bug

导出校验产生的可识别业务错误经过包装后没有被 HTTP 错误映射识别，客户端得到 500 而不是稳定的业务状态码。

# Trigger

让导出方案引用不存在的素材并通过 HTTP 入口提交导出申请，运行 `go test ./tests/concurrency -run '^TestWrappedDomainErrorKeepsStableHTTPCode009$' -count=1`。

# Error

响应为 `500`，错误体包含 `INTERNAL_ERROR`，而预期是可识别的参数错误响应。
