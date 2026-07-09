## Context

ncm-cli 的三个 list 类命令已通过 `addLimitOffset`（`cmd/root.go:92`）注册 `--limit`/`--offset`，client 层经 `setPage`（`internal/client/playlist.go:31` 等）透传上游。但 transform 层只 `json.Unmarshal` 出业务数组、丢弃上游分页上下文，cmd 层 `output.Render` 直出裸数组（`search`/`playlist list`）或 `{tracks:[...]}`（`playlist tracks`）。Agent 拿到结果无法判断是否翻完、下一页 offset，分页入参与出参不对称。

端点分页行为经真实调用上游（`http://106.54.246.136:3000`）实测确认，是本次设计的事实基础：

| 端点 | limit/offset | total 来源 | has_more 来源 |
|---|---|---|---|
| `/cloudsearch` | 真分页（offset=3 返回不同 id） | `result.songCount`（实测 271） | `offset+returned < songCount` |
| `/playlist/track/all` | 真分页（名字是 all 但按 limit/offset 分页，非客户端切片；越界返回空数组 `[]` 非 null） | 端点无 total 字段 | `returned == limit`（满页则可能还有） |
| `/user/playlist` | limit+1 模式（limit=2 返 3 条，多返一条用于判断 more） | 端点无 total | 顶层 `more` 布尔 |

约束：
- client 层契约不变（`setPage` 已透传，分页上下文已在 raw 响应中，无需新端点调用）。
- 网易云无官方文档，端点行为以实测为准（CLAUDE.md 反复强调，名字「all」会骗人）。
- 面向 Agent，输出须机器可解析、可预测；`page` 须让 Agent 自驱动翻页而不依赖外部文档。

## Goals / Non-Goals

**Goals:**

- 三个 list 类命令输出统一的 `page` 子对象 `{limit, offset, total, has_more, next_offset}`
- `total` 在端点提供时填充（search），端点不提供时为 `null`（playlist list / playlist tracks），不为 `null` 牺牲额外请求
- `has_more` 与 `next_offset` 在所有端点均可计算，Agent 据此翻页无需猜测
- 分页推导逻辑集中，避免三处 cmd 重复

**Non-Goals:**

- 不新增 `--page-all` 自动遍历（Agent 对自身 context 预算的把控优于 CLI，由 Agent 用 `page` 自行编排翻页深度）
- 不为 `playlist tracks` 的 `total` 多发 `/playlist/detail` 请求（总数归 `playlist get` 的 `track_count`，保持命令职责单一）
- 不改动 client 层、写命令、单资源读命令（`song get`/`album get`/`playlist get` 不引入 `page`）
- 不改动 `--raw` 行为（`--raw` 直出上游原始 JSON，本身已含 `songCount`/`more`，不包裹 `page`）

## Decisions

### D1：`page` 作为 `data` 的子对象，而非平铺到 `data` 顶层

**选择**：`{ "data": { "songs":[...], "page":{...} } }`，分页元信息收进 `page` 子对象。

**否决的替代**：
- ❌ 平铺 `{ "data": { "songs":[...], "limit":30, "offset":0, ... } }`：分页字段与业务字段混在同一层，Agent 难以区分；单资源命令不带分页时，平铺字段缺省会让 `data` 结构因命令类型而异，不如 `page` 子对象「有则带、无则不带」干净。

**理由**：`page` 子对象把分页元信息与业务数据物理隔离，Agent 用 `.page.has_more` 一眼可读；单资源命令不输出 `page` 时 `data` 仍是纯业务对象，结构可预测。

### D2：`playlist tracks` 的 `total` 留空 `null`，不为它多发请求

**选择**：`/playlist/track/all` 端点无 total 字段，`page.total` 输出 `null`，不为补 total 调 `/playlist/detail`。

**否决的替代**：
- ❌ `playlist tracks` 内部多发一次 `/playlist/detail` 取 `trackCount` 填 `total`：每次翻页多一个请求，慢；且 `trackCount` 是歌单元数据，混进 tracks 返回职责不纯。
- ❌ 复用已缓存的 `playlist get` 结果：CLI 无状态、命令间不共享缓存，不可行。

**理由**：分页命令的职责是「翻页」，`has_more`+`next_offset` 已足够 Agent 编排。`total` 是歌单元数据，归 `playlist get`（已有 `track_count`）。Agent 若需总数，先 `playlist get --id X` 拿 `track_count`。保持命令职责单一。

### D3：`has_more` 按端点取数规则分三类，`next_offset` 统一公式

**选择**：

| 端点 | `total` | `has_more` |
|---|---|---|
| search | `result.songCount` | `offset + returned < total` |
| playlist tracks | `null` | `returned == limit`（满页则可能还有） |
| playlist list | `null` | 上游顶层 `more` 布尔 |

`next_offset` 统一为 `offset + returned`（与 total 有无无关，总能算）。

**否决的替代**：
- ❌ playlist tracks 也用「翻到空数组再停」判断 has_more：要求 Agent 多发一次空请求，浪费往返；`returned==limit` 在当页即可判定（仅整数倍边界时末页会误报 has_more=true，Agent 翻下一页拿到空数组再停，可接受）。
- ❌ user/playlist 不用上游 `more`、自行用 returned 推断：该端点是 limit+1 模式，returned 恒为 limit+1，`returned==limit` 永真会误报；上游 `more` 是为判断翻页专门提供的信号，最可靠。

**理由**：各端点上游提供的分页信号不同，强行统一推导会踩 limit+1 这类反直觉行为；按端点取最可靠的上游信号，规则简单且每条都有实测支撑。`next_offset` 与 total 解耦，保证无 total 端点也能翻页。

### D4：不做 `--page-all`，由 Agent 用 `page` 自行编排

**选择**：不提供 CLI 层自动遍历全量聚合的能力。

**否决的替代**：
- ❌ `--page-all` 自动翻页聚合一把返回：搜索结果可能上千条，全量灌回会放大 Agent context、可能超载；Agent 对自身 context 预算把控更准，应自行决定翻几页。

**理由**：CLI 的职责是「单页可靠返回 + 翻页元信息」，翻页深度是 Agent 的编排决策。`page` 元信息已让翻页可预测，`--page-all` 反而剥夺 Agent 对 context 的控制。

### D5：分页推导集中在 `output` 层辅助函数，cmd 层只填原始值

**选择**：`internal/output` 新增 `Page` 构造辅助（如 `BuildPage(limit, offset, returned, total *int, hasMore bool)`），集中 `next_offset` 计算与字段组装；cmd 层从 transform 拿到 `(items, total, hasMore)` 后调用它构造 `page`，再 `Render`。

**否决的替代**：
- ❌ 三处 cmd 各自手算 `next_offset`、拼 `page` map：逻辑重复，`next_offset`/`has_more` 公式易在三处漂移。

**理由**：分页推导是横切逻辑，集中一处可单测、可复用，cmd 层保持「编排」职责不染指推导细节。

### D6：transform 层返回值携带分页上下文，签名按需扩展

**选择**：
- `SongsFromSearch` 返回 `(songs []Song, total int, err)`——保留 `songCount`
- `PlaylistsFromUser` 返回 `(playlists []Playlist, hasMore bool, err)`——保留 `more`
- `TracksFromPlaylist` 维持返回 `([]Song, err)`——条数由 cmd 层从数组长度取（`returned = len(songs)`），无需改签名

**理由**：每个 transform 只保留其端点真正需要的那个上游信号（search 要 total、user/playlist 要 more、tracks 两者都无只需条数），签名最小化。`TracksFromPlaylist` 不改签名，避免无谓改动。

## Risks / Trade-offs

- **[BREAKING 输出结构变更]** → `search`/`playlist list` 的 `data` 由裸数组改为对象，旧 Agent 工作流解析会断。本 CLI 面向 Agent、尚无外部稳定消费者，且结构变更是本次目的；在 README 与命令 `--help` 的输出契约说明中显式标注新结构，引导迁移。
- **[playlist tracks 整数倍边界 has_more 误报]** → 总数恰为 limit 整数倍时，末页 `returned==limit` 会误报 `has_more=true`，Agent 翻下一页拿到空数组。可接受：`next_offset` 仍正确，Agent 取到空数组即停，多一次空往返；比多发 `/playlist/detail` 换精确 total 更划算。
- **[user/playlist limit+1 让 returned 与 limit 不等]** → Agent 看到 `page.limit=30` 而 `returned=31` 可能困惑。缓解：`page` 如实反映 `returned`（实际返回条数）与 `limit`（请求值），`has_more` 用上游 `more` 不依赖 returned 推断；在 spec scenario 中固化此行为。
- **[上游分页信号未来变更]** → 网易云端点行为无文档保证，`songCount`/`more` 字段可能变。缓解：transform 层对缺失信号做防御（`songCount` 缺失 → `total=null`，`more` 缺失 → 回退 `returned==limit`），不 panic、不报错，降级为「尽力而为」。

## Migration Plan

纯输出结构变更，无数据/配置迁移。部署即生效：list 类命令输出新增 `page` 子对象、`data` 由裸数组改为对象。回滚 = 还原 `internal/transform` 与 `cmd` 三文件即可，无状态残留。Agent 工作流迁移：将 `data[i]` 改读 `data.songs[i]`/`data.playlists[i]`，并按 `data.page.has_more`/`data.page.next_offset` 驱动翻页循环。
