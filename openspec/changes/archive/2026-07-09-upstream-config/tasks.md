## 1. client 层：地址可配置化

- [x] 1.1 `internal/client/client.go`：`const BaseURL` → `var baseURL string` + `SetBaseURL(u)`（trim 空白与尾部斜杠）+ `BaseURL()` getter
- [x] 1.2 `Get()` 开头加 `baseURL == ""` 空值校验，返回 `INVALID_ARGUMENT` + 设置提示
- [x] 1.3 `Get()` 内错误 hint 与 URL 拼接改用 `baseURL` 变量，移除对常量的全部引用

## 2. cmd 层：flag 与环境变量注入

- [x] 2.1 `cmd/root.go`：注册持久化 flag `--upstream <url>`
- [x] 2.2 `cmd/root.go`：`PersistentPreRunE` 实现 flag 优先、`NCM_UPSTREAM` 兜底、两者都缺时返回 error
- [x] 2.3 `cmd/root.go`：导入 `os`/`fmt`，调用 `client.SetBaseURL(u)` 注入

## 3. 文档

- [x] 3.1 `README.md`：移除硬编码地址，新增「配置上游地址」章节（flag + env 示例）
- [x] 3.2 `README.md`：「全局选项」段补 `--upstream` 说明
- [x] 3.3 「设计要点」段删除「上游写死」条目

## 4. 验证

- [x] 4.1 `go build` 通过
- [x] 4.2 `grep <upstream-ip>` 工作区为空
- [x] 4.3 未配置时 `song get` 返回 `INVALID_ARGUMENT` exit 2
- [x] 4.4 配置 `--upstream` 后走到网络层（exit 3，不再因地址缺失失败）
- [x] 4.5 `--help` 不受 PreRun 影响
