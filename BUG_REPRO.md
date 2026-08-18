# Bug

两个并发方案提交都能成功，造成同一草稿状态迁移出现两个赢家，旧版本提交被静默覆盖。

# Trigger

用两个带启动屏障的提交者同时提交同一方案，运行 `go test -race ./tests/concurrency -run '^TestConcurrentSchemeTransitionHasSingleWinner011$' -count=1`。

# Error

测试报告 `winners=2 conflicts=0, want one of each`，而预期是一个成功和一个版本冲突。
