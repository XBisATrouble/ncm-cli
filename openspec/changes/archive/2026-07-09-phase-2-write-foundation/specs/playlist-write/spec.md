## ADDED Requirements

### Requirement: 新建歌单

`playlist create` SHALL 通过 `--name` 新建歌单，遵循写操作安全模型（`--confirm` / `--dry-run`）。成功后 SHALL 在 `data` 内回显新歌单 `id`（string）与 `name`，供 Agent 串联后续操作。

#### Scenario: 新建歌单成功
- **WHEN** Agent 执行 `ncm-cli playlist create --name "夜跑歌单" --confirm`
- **THEN** CLI 新建歌单并返回 `{"data": {"id": "<新歌单id>", "name": "夜跑歌单", "mutating": true}}`

#### Scenario: 缺少名称
- **WHEN** `--name` 缺失
- **THEN** CLI 返回 `error.code` 为 `INVALID_ARGUMENT`（exit 2）

#### Scenario: 预览新建
- **WHEN** Agent 执行 `ncm-cli playlist create --name "夜跑歌单" --dry-run`
- **THEN** CLI 不写入，返回 `{"data": {"name": "夜跑歌单", "mutating": false, "dry_run": true}}`

### Requirement: 删除歌单

`playlist delete` SHALL 通过 `--id` 删除歌单（支持逗号分隔多个 id），遵循写操作安全模型。删除不可逆，`hint`/预览 SHALL 明确提示。

#### Scenario: 删除歌单成功
- **WHEN** Agent 执行 `ncm-cli playlist delete --id 6812423091 --confirm`
- **THEN** CLI 删除该歌单并返回 `{"data": {"deleted_ids": ["6812423091"], "mutating": true}}`

#### Scenario: 预览删除
- **WHEN** Agent 执行 `ncm-cli playlist delete --id 6812423091 --dry-run`
- **THEN** CLI 不写入，回显将删除的 id 列表，`mutating` 为 false、`dry_run` 为 true

#### Scenario: 缺少 id
- **WHEN** `--id` 缺失
- **THEN** CLI 返回 `error.code` 为 `INVALID_ARGUMENT`（exit 2）

### Requirement: 歌单添加歌曲

`playlist add-song` SHALL 通过 `--pid`（目标歌单）与 `--song-ids`（逗号分隔的歌曲 id）向歌单添加歌曲，遵循写操作安全模型。

#### Scenario: 添加歌曲成功
- **WHEN** Agent 执行 `ncm-cli playlist add-song --pid 6812423091 --song-ids 347230,347231 --confirm`
- **THEN** CLI 向歌单添加指定歌曲并返回 `{"data": {"pid": "6812423091", "song_ids": ["347230","347231"], "mutating": true}}`

#### Scenario: 预览添加
- **WHEN** 带 `--dry-run`
- **THEN** CLI 不写入，回显将添加的 `pid` 与 `song_ids`，`mutating` 为 false、`dry_run` 为 true

#### Scenario: 缺少必填参数
- **WHEN** `--pid` 或 `--song-ids` 缺失
- **THEN** CLI 返回 `error.code` 为 `INVALID_ARGUMENT`（exit 2）

### Requirement: 歌单移除歌曲

`playlist remove-song` SHALL 通过 `--pid` 与 `--song-ids` 从歌单移除歌曲，遵循写操作安全模型。

#### Scenario: 移除歌曲成功
- **WHEN** Agent 执行 `ncm-cli playlist remove-song --pid 6812423091 --song-ids 347230 --confirm`
- **THEN** CLI 从歌单移除指定歌曲并返回 `{"data": {"pid": "6812423091", "song_ids": ["347230"], "mutating": true}}`

#### Scenario: 预览移除
- **WHEN** 带 `--dry-run`
- **THEN** CLI 不写入，回显将移除的 `pid` 与 `song_ids`，`mutating` 为 false、`dry_run` 为 true
