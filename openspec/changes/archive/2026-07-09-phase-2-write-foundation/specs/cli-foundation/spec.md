## MODIFIED Requirements

### Requirement: 统一输出包裹

CLI SHALL 将所有成功结果包裹为 `{ "data": <payload> }`，所有失败包裹为 `{ "error": { "code": <string>, "message": <string>, "hint"?: <string> } }`。对有副作用的写命令，成功输出的 `data` 内 SHALL 携带 `"mutating": true` 标记，供 Agent 识别该命令改动了账号数据。

#### Scenario: 成功输出
- **WHEN** 命令成功
- **THEN** CLI 输出 `{"data": ...}` 到 stdout，并以 exit code 0 退出

#### Scenario: 失败输出
- **WHEN** 命令失败
- **THEN** CLI 输出 `{"error": {"code","message"}}`（`hint` 可选）到 stdout，并以非零 exit code 退出

#### Scenario: 写操作副作用标记
- **WHEN** 一条写命令带 `--confirm` 真实执行成功
- **THEN** CLI 输出的 `data` 内含 `"mutating": true`

#### Scenario: 只读命令无副作用标记
- **WHEN** 一条只读命令成功
- **THEN** CLI 输出的 `data` 内不含 `mutating` 字段（等价于无副作用）

## ADDED Requirements

### Requirement: 写操作安全模型

所有有副作用的写命令 SHALL 遵循统一的执行门控：默认拒绝执行，须显式 `--confirm` 才真实写入，或以 `--dry-run` 预览而不写入。CLI SHALL NOT 使用交互式 y/n 确认（面向 Agent，无法回车会阻塞）。

#### Scenario: 默认拒绝执行
- **WHEN** 写命令未带 `--confirm` 且未带 `--dry-run`
- **THEN** CLI 返回 `error.code` 为 `INVALID_ARGUMENT`（exit 2），`hint` 提示「写操作需 `--confirm` 或用 `--dry-run` 预览」，且不向上游发送写请求

#### Scenario: --dry-run 预览不写入
- **WHEN** 写命令带 `--dry-run`
- **THEN** CLI 不向上游发送写请求，输出 `{"data": {..., "mutating": false, "dry_run": true}}`，回显将要执行的操作（目标 id、涉及的 song_ids 等），exit 0

#### Scenario: --confirm 真实执行
- **WHEN** 写命令带 `--confirm`
- **THEN** CLI 向上游发送写请求，成功后输出 `{"data": {..., "mutating": true}}`，exit 0

#### Scenario: --dry-run 优先于 --confirm
- **WHEN** 写命令同时带 `--dry-run` 与 `--confirm`
- **THEN** CLI 按 `--dry-run` 处理（预览、不写入）

### Requirement: client 写请求能力

client 层 SHALL 提供 `Post` 以承载上游写端点，并与 `Get` 共享同一套响应处理：HTTP 非 200 映射、上游 `code 301/302 → NOT_LOGGED_IN`、非法 JSON → `UPSTREAM_ERROR`、未配置上游地址 → `INVALID_ARGUMENT`。

#### Scenario: 写请求复用错误映射
- **WHEN** 写请求收到上游 `code` 为 301 或 302
- **THEN** CLI 返回 `error.code` 为 `NOT_LOGGED_IN`（exit 1），与只读命令一致

#### Scenario: 写请求未配置上游
- **WHEN** 未配置上游地址（无 `--upstream` 且无 `NCM_UPSTREAM`）即调用写命令
- **THEN** CLI 返回 `error.code` 为 `INVALID_ARGUMENT`（exit 2），提示配置方式
