# Bug

两个过期扫描器同时处理同一导出时，虽然状态只成功变更一次，通知和审计副作用却会重复执行。

# Trigger

用测试屏障让两个扫描批次在读取阶段重叠，运行 `go test -race ./internal/application -run '^TestConcurrentExpiryEmitsSideEffectsOnce016$' -count=1`。

# Error

测试报告 `successful expiry transitions = 2, want 1`，并观察到重复的过期通知或审计事件。
