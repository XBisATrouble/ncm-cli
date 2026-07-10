## MODIFIED Requirements

### Requirement: 歌单添加歌曲

`playlist add-song` SHALL 通过 `--id`（目标歌单 id）与 `--song-ids`（逗号分隔的歌曲 id）向歌单添加歌曲，`--pid` 为 `--id` 的等价 alias（绑同一变量，向后兼容），遵循写操作安全模型（`--confirm` / `--dry-run`）。

SHALL 在 cmd 层默认将 `--song-ids` 反转后发往上游，保证「传正序得正序」（单首反转无影响）；调用方已手动按反序传入时可通过 `--no-reverse` 跳过反转、原样发上游。`internal/client` SHALL 如实透传调用方给定的顺序，不做入参改写。

输出 SHALL 回显 `pid`（歌单 id）、`song_ids`（按传入顺序）、`written_order`（实际发往上游的顺序，即默认反转后的数组）、`order: "preserved"`。真实执行（非 dry-run）SHALL 附带 `hint` 字段，提示 `mutating` 仅代表请求被上游接受、不代表已实际落盘，登录态失效时上游可能返回 `body.code=200` 但静默不写入，可用 `playlist get` 的 `track_count` 交叉确认。

**已知限制**：上游 `/playlist/tracks` `op=add` 多首时逐首 prepend 到歌单头部——新歌之间顺序与传入相反（由默认反转修正），但非空追加时新歌会出现在歌单**头部**而非尾部（上游 prepend 限制，已实测）。默认反转仅保证「新歌之间顺序 = 传入顺序」；若需将新歌追加到尾部，须改用 `playlist reorder-songs`。

#### Scenario: 添加多首歌曲成功（默认反转）
- **WHEN** Agent 执行 `ncm-cli playlist add-song --id 6812423091 --song-ids 347230,347231,347232 --confirm`
- **THEN** CLI 将 song_ids 反转为 `[347232,347231,347230]` 后发往上游，返回 `{"data": {"pid": "6812423091", "song_ids": ["347230","347231","347232"], "written_order": ["347232","347231","347230"], "order": "preserved", "mutating": true, "hint": "<交叉确认提示>"}}`

#### Scenario: 单首添加（反转无影响）
- **WHEN** Agent 执行 `ncm-cli playlist add-song --id 6812423091 --song-ids 347230 --confirm`
- **THEN** CLI 发往上游 `[347230]`，`written_order` 为 `["347230"]`，`order` 为 `"preserved"`

#### Scenario: 跳过反转（调用方已手动反序）
- **WHEN** Agent 执行 `ncm-cli playlist add-song --id 6812423091 --song-ids 347232,347231,347230 --no-reverse --confirm`
- **THEN** CLI 原样发上游 `[347232,347231,347230]`，`written_order` 为 `["347232","347231","347230"]`，`order` 为 `"preserved"`

#### Scenario: 使用 --pid alias
- **WHEN** Agent 执行 `ncm-cli playlist add-song --pid 6812423091 --song-ids 347230,347231 --confirm`
- **THEN** CLI 等价于 `--id`，正常执行并返回相同结构

#### Scenario: 预览添加
- **WHEN** Agent 带 `--dry-run`
- **THEN** CLI 不写入，回显 `pid`、`song_ids`（传入顺序）、`written_order`（预览将发上游的顺序）、`order`，`mutating` 为 false、`dry_run` 为 true，不带 `hint`

#### Scenario: 缺少必填参数
- **WHEN** `--id`（与 `--pid` 均缺失）或 `--song-ids` 缺失
- **THEN** CLI 返回 `error.code` 为 `INVALID_ARGUMENT`（exit 2）

### Requirement: 歌单移除歌曲

`playlist remove-song` SHALL 通过 `--id`（目标歌单 id）与 `--song-ids`（逗号分隔的歌曲 id）从歌单移除歌曲，`--pid` 为 `--id` 的等价 alias（绑同一变量，向后兼容），遵循写操作安全模型（`--confirm` / `--dry-run`）。移除顺序无关，SHALL NOT 对 `--song-ids` 做反转。

输出 SHALL 回显 `pid`（歌单 id）、`song_ids`（按传入顺序）。真实执行（非 dry-run）SHALL 附带 `hint` 字段，提示 `mutating` 仅代表请求被上游接受、不代表已实际落盘，登录态失效时上游可能返回 `body.code=200` 但静默不写入，可用 `playlist get` 的 `track_count` 交叉确认。

#### Scenario: 移除歌曲成功
- **WHEN** Agent 执行 `ncm-cli playlist remove-song --id 6812423091 --song-ids 347230,347231 --confirm`
- **THEN** CLI 从歌单移除指定歌曲并返回 `{"data": {"pid": "6812423091", "song_ids": ["347230","347231"], "mutating": true, "hint": "<交叉确认提示>"}}`

#### Scenario: 使用 --pid alias
- **WHEN** Agent 执行 `ncm-cli playlist remove-song --pid 6812423091 --song-ids 347230 --confirm`
- **THEN** CLI 等价于 `--id`，正常执行并返回相同结构

#### Scenario: 预览移除
- **WHEN** Agent 带 `--dry-run`
- **THEN** CLI 不写入，回显 `pid` 与 `song_ids`，`mutating` 为 false、`dry_run` 为 true，不带 `hint`

#### Scenario: 缺少必填参数
- **WHEN** `--id`（与 `--pid` 均缺失）或 `--song-ids` 缺失
- **THEN** CLI 返回 `error.code` 为 `INVALID_ARGUMENT`（exit 2）
