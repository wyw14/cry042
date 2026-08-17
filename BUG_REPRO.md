# Bug 是什么

恢复定稿时沿用原 ID、状态、版本和快照，仓储随后覆盖历史定稿。

# 如何触发

对 ID 为 `published-article` 的 V12 定稿调用新版本派生；或运行 `go test ./tests -run TestRestoreDerivesIndependentDraftFromFinalSnapshot -count=1`。

# 错误信息

测试报告 `restore did not create an independent draft`。
