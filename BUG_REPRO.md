# Bug 是什么

取消导出仍可通过上级目录路径生成 ZIP，任务被标为成功且失败证据丢失。

# 如何触发

取消 context 后使用 `../escaped` 任务 ID 和 `../raw` 预设调用本地 writer；或运行 `go test ./tests -run TestCancelledExportCannotEscapeControlledPackageDirectory -count=1`。

# 错误信息

测试报告 `cancelled traversal export unexpectedly succeeded` 或发现 `escaped.zip` 位于受控目录外。
