# Bug

相同幂等键的并发导出创建会落下多份申请，导致审批列表和后续过期处理重复。

# Trigger

让两个创建请求在同一幂等键下同时进入导出申请流程，运行 `go test -race ./tests/concurrency -run '^TestExportIdempotencyUnderConcurrentCreate006$' -count=1`。

# Error

测试报告 `idempotency key admitted 8 creates and 0 conflicts`，而预期只有一个创建成功。
