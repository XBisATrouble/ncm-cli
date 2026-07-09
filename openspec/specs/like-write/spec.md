# like-write Specification

## Purpose
TBD - created by archiving change phase-2-write-foundation. Update Purpose after archive.
## Requirements
### Requirement: 喜欢歌曲

`like like` SHALL 通过 `--id` 将歌曲加入红心（喜欢），遵循写操作安全模型（`--confirm` / `--dry-run`）。

#### Scenario: 喜欢成功
- **WHEN** Agent 执行 `ncm-cli like like --id 347230 --confirm`
- **THEN** CLI 将该歌曲加入红心并返回 `{"data": {"id": "347230", "liked": true, "mutating": true}}`

#### Scenario: 预览喜欢
- **WHEN** Agent 执行 `ncm-cli like like --id 347230 --dry-run`
- **THEN** CLI 不写入，返回 `{"data": {"id": "347230", "liked": true, "mutating": false, "dry_run": true}}`

#### Scenario: 缺少 id
- **WHEN** `--id` 缺失
- **THEN** CLI 返回 `error.code` 为 `INVALID_ARGUMENT`（exit 2）

### Requirement: 取消喜欢歌曲

`like unlike` SHALL 通过 `--id` 将歌曲移出红心（取消喜欢），遵循写操作安全模型。

#### Scenario: 取消喜欢成功
- **WHEN** Agent 执行 `ncm-cli like unlike --id 347230 --confirm`
- **THEN** CLI 将该歌曲移出红心并返回 `{"data": {"id": "347230", "liked": false, "mutating": true}}`

#### Scenario: 预览取消喜欢
- **WHEN** 带 `--dry-run`
- **THEN** CLI 不写入，返回 `{"data": {"id": "347230", "liked": false, "mutating": false, "dry_run": true}}`

#### Scenario: 未登录
- **WHEN** 在未登录态下调用
- **THEN** CLI 返回 `error.code` 为 `NOT_LOGGED_IN`（exit 1）

