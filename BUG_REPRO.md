# Bug

风险扫描写入告警失败时仍返回成功，调用方会据此发送通知，但数据库里没有对应的可追溯告警。

# Trigger

让风险仓储在扫描写入阶段返回持久化错误，运行 `go test ./internal/application -run '^TestRiskSweepPropagatesPersistenceFailure013$' -count=1`。

# Error

测试报告 `Sweep error = <nil>, want persistence failure`。
