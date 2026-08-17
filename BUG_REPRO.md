# Bug 是什么

证书早于计划发布时间过期的素材仍被判定为可用，仓储读取还会延长到期时间。

# 如何触发

创建一个授权在计划发布前一秒到期的图片素材并检查可用性；或运行 `go test ./tests -run TestAssetMustRemainLicensedAtScheduledPublication -count=1`。

# 错误信息

测试报告 `expired asset reported available`。
