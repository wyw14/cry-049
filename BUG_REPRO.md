# Bug

通知、回调和调度事件的列表把内部可变对象直接交给调用方，调用方修改读取结果后会污染后台保存的状态。

# Trigger

读取各类适配器列表并修改返回对象的字段，再读取后台状态，运行 `go test ./tests/concurrency -run '^TestAdapterListReturnsDetachedSnapshots008$' -count=1`。

# Error

测试报告 `notification snapshot leaked mutable state`，被调用方改写的正文或执行时间出现在原始记录中。
