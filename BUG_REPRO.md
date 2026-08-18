# Bug

文件对象已经写入后，资产仓储创建失败不会清理该对象，反复失败会留下无法关联的孤立文件。

# Trigger

让仓储在创建资产时返回版本或唯一约束错误，再执行上传流程，运行 `go test ./internal/application -run '^TestUploadRemovesStoredObjectWhenRepositoryCreateFails012$' -count=1`。

# Error

测试报告 `stored object cleanup = []string(nil), want one deleted key`。
