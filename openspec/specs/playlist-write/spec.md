# playlist-write Specification

## Purpose
TBD - created by archiving change phase-2-write-foundation. Update Purpose after archive.
## Requirements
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

### Requirement: 歌单内歌曲重排

`playlist reorder-songs` SHALL 通过 `--id`（歌单 id）与 `--by`（排序规则）重排歌单**内**歌曲顺序并写回上游，遵循写操作安全模型（`--confirm` / `--dry-run`）。本 change `--by` 仅支持 `album`——按 `(专辑发布时间 publishTime, 碟号 cd, 曲目号 no)` 升序排列。排序器 SHALL 为纯函数，`--dry-run` 预览与写回共用同一排序结果。成功（写回或 dry-run）SHALL 返回 `{song_ids: [...], tracks: [<song 精简对象>], mutating}`。

排序 SHALL 只改顺序不增删：排序前后 song_id 集合必须相同。边界规则：无专辑歌曲（`al.id` 为 0/空/缺失）SHALL 放最后并保持歌单原相对顺序；`publishTime` 相同 SHALL 按 `album.id` 数值升序破平；同碟同号 SHALL 保持原序兜底。某专辑发布时间查不到时 SHALL 保持其歌曲原相对位置并输出 `log` 提示，不静默丢弃。

#### Scenario: 按专辑时间线重排成功
- **WHEN** Agent 执行 `ncm-cli playlist reorder-songs --id 18133165655 --by album --confirm`
- **THEN** CLI 按 `(publishTime, cd, no)` 升序重排并写回，返回 `{"data": {"song_ids": ["..."], "tracks": [<song 精简对象>], "mutating": true}}`

#### Scenario: 预览重排（不写回）
- **WHEN** Agent 执行 `ncm-cli playlist reorder-songs --id 18133165655 --by album --dry-run`
- **THEN** CLI 不触达写端点，返回排好的序列 `{"data": {"song_ids": ["..."], "tracks": [...], "mutating": false, "dry_run": true}}`

#### Scenario: 写回前集合一致性校验失败
- **WHEN** 排序后写回前重新拉取的 song_id 集合与排序时不一致（歌单被外部改动）
- **THEN** CLI 拒绝写回并输出集合差异 diff，不写入

#### Scenario: 无专辑歌曲置于末尾
- **WHEN** 歌单含 `al.id` 为 0/空/缺失的歌曲
- **THEN** 这些歌曲 SHALL 排在末尾并彼此保持歌单原相对顺序

#### Scenario: 缺少 id 或规则非法
- **WHEN** `--id` 缺失，或 `--by` 取值非 `album`
- **THEN** CLI 返回 `error.code` 为 `INVALID_ARGUMENT`（exit 2）

#### Scenario: 缺少确认
- **WHEN** 既无 `--confirm` 也无 `--dry-run`
- **THEN** CLI 拒绝执行，返回 `INVALID_ARGUMENT`（exit 2），不触达写端点

#### Scenario: 未登录
- **WHEN** 未登录态下执行写回
- **THEN** CLI 返回 `error.code` 为 `NOT_LOGGED_IN`

### Requirement: 歌单间重排

`playlist reorder` SHALL 通过 `--order`（歌单 id 逗号分隔序列）调整用户账号下多个歌单**之间**的先后顺序并写回，遵循写操作安全模型。此命令与 `reorder-songs` 是不同功能（前者排歌单，后者排歌单内歌曲）。成功 SHALL 返回新的歌单 id 顺序与 `mutating` 标记。

#### Scenario: 调整歌单顺序成功
- **WHEN** Agent 执行 `ncm-cli playlist reorder --order 111,222,333 --confirm`
- **THEN** CLI 按给定序列写回歌单顺序，返回 `{"data": {"order": ["111", "222", "333"], "mutating": true}}`

#### Scenario: 预览歌单顺序
- **WHEN** Agent 执行 `ncm-cli playlist reorder --order 111,222,333 --dry-run`
- **THEN** CLI 不写入，回显将要设置的顺序，`mutating` 为 false、`dry_run` 为 true

#### Scenario: 缺少 order
- **WHEN** `--order` 缺失或无有效 id
- **THEN** CLI 返回 `error.code` 为 `INVALID_ARGUMENT`（exit 2）

### Requirement: 歌单元数据编辑

`playlist rename` / `playlist set-desc` / `playlist set-tags` SHALL 分别通过 `--id` 加 `--name` / `--desc` / `--tags`（标签逗号分隔）编辑歌单的名称、描述、标签并写回上游，遵循写操作安全模型。成功 SHALL 在 `data` 内回显歌单 id 与被修改的字段值，带 `mutating` 标记。

#### Scenario: 改名成功
- **WHEN** Agent 执行 `ncm-cli playlist rename --id 6812423091 --name "新名字" --confirm`
- **THEN** CLI 写回新名称，返回 `{"data": {"id": "6812423091", "name": "新名字", "mutating": true}}`

#### Scenario: 改描述成功
- **WHEN** Agent 执行 `ncm-cli playlist set-desc --id 6812423091 --desc "夜跑专用" --confirm`
- **THEN** CLI 写回新描述，返回 `{"data": {"id": "6812423091", "desc": "夜跑专用", "mutating": true}}`

#### Scenario: 改标签成功
- **WHEN** Agent 执行 `ncm-cli playlist set-tags --id 6812423091 --tags "跑步,流行" --confirm`
- **THEN** CLI 写回新标签，返回 `{"data": {"id": "6812423091", "tags": ["跑步", "流行"], "mutating": true}}`

#### Scenario: 预览元数据编辑
- **WHEN** Agent 对任一元数据命令加 `--dry-run`
- **THEN** CLI 不写入，回显将要设置的字段值，`mutating` 为 false、`dry_run` 为 true

#### Scenario: 缺少必填参数
- **WHEN** `--id` 缺失，或对应的 `--name` / `--desc` / `--tags` 缺失
- **THEN** CLI 返回 `error.code` 为 `INVALID_ARGUMENT`（exit 2）

