# Bug 是什么

同一渠道的重叠时间窗口允许两条内容同时发布。

# 如何触发

创建两条相差十五分钟、窗口各四十五分钟的公众号定稿，依次发布；或运行 `go test ./tests -run TestPublishedContentExcludesOverlappingChannelWindow -count=1`。

# 错误信息

测试报告 `overlap should be rejected, got <nil>`。
