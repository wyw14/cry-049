# Bug

本地存储接受带有 `..` 的对象键，读取或写入时可以越过受控存储根目录访问外部文件。

# Trigger

用父目录遍历形式的对象键调用存储接口，运行 `go test ./tests/repository -run '^TestStorageRejectsParentTraversal015$' -count=1`。

# Error

测试报告 `parent traversal opened a file outside the storage root`。
