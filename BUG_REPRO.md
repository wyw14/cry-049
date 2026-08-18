# Bug

方案仓储读取结果中的资产引用和色卡引用仍与保存对象共享切片，预览层的临时修改会污染持久化方案。

# Trigger

读取方案后修改返回对象的引用切片，再次读取同一方案，运行 `go test ./tests/repository -run '^TestSchemeReadReturnsDetachedReferenceSlices014$' -count=1`。

# Error

测试报告 `asset refs leaked through read`，读取结果出现了调用方写入的 `asset-tampered`。
