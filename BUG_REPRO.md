# Bug 是什么

模板更新会重写已经定稿的内容和模板版本，而不是只更新可变草稿。

# 如何触发

让一个草稿和一个定稿引用模板 V1，发布含新锁定文案的 V2 后执行批量传播；或运行 `go test ./tests -run TestTemplateUpdateCannotRewriteFinalContent -count=1`。

# 错误信息

测试报告 `final content was rewritten` 并显示定稿已变成模板 V2。
