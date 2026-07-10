# discover-write Specification

## Purpose
TBD - created by archiving change recommendation-data-foundation. Update Purpose after archive.
## Requirements
### Requirement: 日推不喜欢

`discover dislike` SHALL 通过 `--id` 将指定歌曲从当前每日推荐中标记为不喜欢，遵循写操作安全模型（`--confirm` / `--dry-run`）。client 写端点须 `setNoCache` 注入唯一 timestamp。此命令需登录。

上游 `/recommend/songs/dislike?id=` 成功时返回 `code:200` 且 `data` 为**替补进来的新歌**（旧版结构 `artists`/`album`/`duration`/`alias`，含 `position` 表示被替换位置）；当 id 不在今日日推池时上游返回业务码 **432「今日暂无更多推荐」**，CLI SHALL 将其识别为语义错误（携带上游 message）而非笼统的 `UPSTREAM_ERROR`。

#### Scenario: 标记不喜欢成功
- **WHEN** Agent 对今日日推中现存歌曲执行 `ncm-cli discover dislike --id <daily_song_id> --confirm`
- **THEN** CLI 标记不喜欢并返回替补歌精简对象，附 `mutating: true`

#### Scenario: 预览不喜欢
- **WHEN** 带 `--dry-run`
- **THEN** CLI 不写入，返回 `{ id, mutating: false, dry_run: true }`

#### Scenario: 歌曲不在今日日推池
- **WHEN** 传入的 `--id` 不在当前每日推荐列表中
- **THEN** CLI 返回携带上游 `432 今日暂无更多推荐` 语义的错误，而非 `UPSTREAM_ERROR`

#### Scenario: 缺少 id
- **WHEN** `--id` 缺失
- **THEN** CLI 返回 `error.code` 为 `INVALID_ARGUMENT`（exit 2）

#### Scenario: 未登录
- **WHEN** 未登录时调用
- **THEN** CLI 返回 `error.code` 为 `NOT_LOGGED_IN`

### Requirement: 私人 FM 垃圾桶

`discover fm-trash` SHALL 通过 `--id` 将指定歌曲移入私人 FM 垃圾桶（不再于 FM 中推送），遵循写操作安全模型（`--confirm` / `--dry-run`）。client 写端点须 `setNoCache`。此命令需登录。

上游 `/fm_trash?id=` 成功时返回 `{songs,count,code:200}`；不校验 id 是否在当前 FM 流，任意 id 均返回 200，写成功以自身响应为准（陷阱⑩：写后勿即时读验证）。

#### Scenario: 移入垃圾桶成功
- **WHEN** Agent 执行 `ncm-cli discover fm-trash --id 347230 --confirm`
- **THEN** CLI 将该歌曲移入 FM 垃圾桶并返回 `{ id, mutating: true }`

#### Scenario: 预览移入垃圾桶
- **WHEN** 带 `--dry-run`
- **THEN** CLI 不写入，返回 `{ id, mutating: false, dry_run: true }`

#### Scenario: 缺少 id
- **WHEN** `--id` 缺失
- **THEN** CLI 返回 `error.code` 为 `INVALID_ARGUMENT`（exit 2）

#### Scenario: 未登录
- **WHEN** 未登录时调用
- **THEN** CLI 返回 `error.code` 为 `NOT_LOGGED_IN`

