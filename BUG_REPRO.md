# Bug

调度器收到已经取消的 context 后仍会把待处理事件标记为已触发，取消请求留下了不可逆的后台状态变化。

# Trigger

在 Tick 开始前取消调度 context，然后执行一次调度循环，运行 `go test ./tests/concurrency -run '^TestSchedulerTickHonorsCanceledContext010$' -count=1`。

# Error

测试得到 `Tick error = <nil>, want context cancellation`，并发现事件的 fired 状态已经被修改。
