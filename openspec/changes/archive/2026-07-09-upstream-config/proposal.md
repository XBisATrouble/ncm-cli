## Why

ncm-cli 是开源项目，Phase 1 把上游 NeteaseCloudMusicApi Enhanced 的私有部署地址 `http://localhost:3000` 以 `const BaseURL` 写死在 `internal/client/client.go`，并随 commit 推送到公开 GitHub 仓库，造成私有服务器地址泄露。任何 clone 或浏览历史的人都可拿到该地址并直接访问上游实例。需要立即消除硬编码，改为调用方自行配置。

## What Changes

- 上游地址从 `client.BaseURL` 常量改为包级私有变量 `baseURL`，通过 `client.SetBaseURL()` / `client.BaseURL()` 访问。
- 新增全局持久化 flag `--upstream <url>`，等价环境变量 `NCM_UPSTREAM`，flag 优先于环境变量。
- `rootCmd` 的 `PersistentPreRunE` 在任意子命令执行前注入上游地址；两者都缺时直接返回错误，拒绝发起请求。
- `client.Get()` 在 `baseURL` 为空时返回 `INVALID_ARGUMENT`（exit 2）并提示设置方式，作为 PreRun 之后的双保险。
- README 移除所有硬编码地址，新增「配置上游地址」章节与 `--upstream` 全局选项说明。
- 同步修正 phase-1-readonly 遗留设计描述中「base URL 写死」的表述（本 change 的 spec delta 覆盖之）。

Non-goals：不引入配置文件 / viper（CLI 面向 Agent，flag+env 足够，零新依赖）；不管理 cookie/登录态（仍由上游服务端保管）；不清理 git 历史（属仓库运维操作，由 change 之外的步骤处理）。

## Capabilities

### Modified Capabilities
- `cli-foundation`: 上游地址由写死改为可配置（`--upstream` flag / `NCM_UPSTREAM` 环境变量），未配置时拒绝请求并返回 `INVALID_ARGUMENT`。

## Impact

- 代码：`internal/client/client.go`（常量→变量+setter/getter+空值校验）、`cmd/root.go`（新增 flag 与 PreRun 注入）、`README.md`。
- 契约：新增「未配置上游地址」这一 `INVALID_ARGUMENT` 触发场景，exit code 2，行为与既有参数错误一致，不破坏既有错误模型。
- 依赖：无新增（仅用 cobra 已有能力 + 标准库 `os`/`strings`）。
- 使用方式：所有调用必须先配置上游地址（flag 或 env），旧用法 `ncm-cli song get --id 123` 不再直接可用——这是有意的破坏性变更，以阻断泄露地址的继续使用。
