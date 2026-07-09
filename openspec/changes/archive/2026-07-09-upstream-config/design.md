## Context

ncm-cli 开源后，Phase 1 写死的上游地址 `http://localhost:3000` 随公开 commit 泄露。本 change 把上游地址改为调用方配置，消除硬编码。技术栈不变（Go + spf13/cobra），仅触及 client 层与 root 命令的配置注入。

## Goals / Non-Goals

**Goals:**
- 上游地址零硬编码，源码与 README 中不再出现任何具体部署地址。
- 提供 flag（`--upstream`）与环境变量（`NCM_UPSTREAM`）两条等价配置通道，flag 优先。
- 未配置时快速失败、提示明确，不发起任何网络请求。
- 零新增依赖。

**Non-Goals:**
- 配置文件 / viper（面向 Agent，flag+env 足够）。
- cookie/登录态管理（仍由上游服务端保管）。
- git 历史清理（仓库运维操作，独立于本 change）。
- 多上游 / 故障转移（单一上游足够）。

## Decisions

### D1: 常量改为包级变量 + setter/getter

`const BaseURL` → `var baseURL string` + `SetBaseURL(u)` / `BaseURL()`。`SetBaseURL` 去掉首尾空白与尾部斜杠，避免与 `path` 拼接时出现双斜杠。包级私有，仅由 root 命令在启动时注入，保持 client 层无外部依赖。

### D2: flag + 环境变量，flag 优先

`--upstream` 注册为 `rootCmd` 的持久化 flag；`PersistentPreRunE` 中先取 flag，为空再取 `NCM_UPSTREAM`。理由：flag 适合一次性调用与脚本显式传参，env 适合 Agent 长会话内统一设定；flag 优先保证单次覆盖能力。不引入 viper，避免为单字符串配置引入整套配置框架。

### D3: PreRun 注入 + Get 内空值双保险

`PersistentPreRunE` 在子命令执行前注入地址，两者都缺时返回 error（经 `Execute()` 映射为 `INVALID_ARGUMENT`，exit 2）。同时在 `client.Get()` 开头校验 `baseURL == ""`，作为 PreRun 之后的双保险（防 help/特殊路径绕过 PreRun 仍触达 client）。两层都返回 `INVALID_ARGUMENT`，与既有「参数非法」语义一致。

### D4: 破坏性变更，不保留写死默认值

不在代码里保留任何默认上游地址（哪怕占位）。旧用法 `ncm-cli song get --id 123` 不加配置直接失败。这是有意的：保留默认值等于换个地方继续硬编码，且会掩盖「未配置」状态。

## Risks

- **破坏既有调用方**：所有旧命令需补 `--upstream` 或 `NCM_UPSTREAM`。可接受——项目刚开源、用户极少，且泄露地址本就应停止使用。
- **PreRun 绕过**：理论上 cobra 对 help 等命令不触发 PersistentPreRun，但 help 不调用 client，无风险；`Get` 内空值校验兜底其余路径。
