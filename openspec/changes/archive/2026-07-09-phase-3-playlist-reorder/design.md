## Context

Phase 3 是 ROADMAP「歌单重排（整理亮点）」的落地，Phase 2 写操作安全模型（`guardWrite` / `renderMutation` / `addWriteFlags`，见 `cmd/write.go`、`cmd/playlist.go`）已归档就绪。本 change 是继 Phase 2 建删歌单/增删歌之后消费该模型的第二批写命令，核心是 `reorder-songs`（歌单内歌曲重排），另含 `reorder`（歌单间重排）与元数据编辑三命令。

三层架构不变：`cmd/`（cobra 子命令）→ `internal/client/`（一方法一端点）→ `internal/transform/`（瘦身与排序）。排序是本 change 唯一的新算法域，其余为端点对接。

关键约束：**上游写端点均未在本仓库验证过**。上游为 NeteaseCloudMusicApi Enhanced，端点路径/方法/参数名/返回结构/登录态需在 apply 阶段用 `bin/` 下一次性 demo 实测（遵循 CLAUDE.md「新接触端点先写 demo 验证」）。

## Goals / Non-Goals

**Goals:**
- 落地 `playlist reorder-songs --by album`：按 `(publishTime, cd, no)` 升序重排并写回。
- 排序器为纯函数式 transform，`--dry-run` 与写回共用同一结果。
- 落地 `playlist reorder`（歌单间）与元数据编辑三命令，全部复用 Phase 2 安全模型。
- 边界规则明确、可测（无专辑置尾、破平、只改顺序不增删、写回前一致性校验）。

**Non-Goals:**
- 其他排序键（`bpm`/`mood`/`era`）与多规则组合排序。
- 歌单增删歌、建删歌单（Phase 2 已交付）。
- 云盘 / 播放行为（Phase 4）。

## Decisions

### D1 — 排序器是纯函数，与数据获取、写回三段解耦
`SortByAlbum(tracks) []track` 只接收已带排序键（`al.id`/`cd`/`no`/`publishTime`）的歌曲切片，返回新顺序，不做 IO。数据获取（拉 tracks + 并发拉 album publishTime）与写回（调上游端点）在 cmd/client 层。
- **为什么**：排序逻辑是本 change 唯一需单测的算法；纯函数可对破平、无专辑、多碟、空歌单等边界穷举测试，无需 mock 网络。`--dry-run` 与写回共用同一函数，保证「预览即所得」。
- **备选**：排序内嵌 client 拉数据 —— 否，无法单测且违反三层职责。

### D2 — 排序键与破平顺序
主→次：`publishTime` 升序 → `cd` 升序（上游为字符串如 `"1"`，转 int 比较）→ `no` 升序。破平：`publishTime` 相同按 `album.id` 数值升序；同碟同号保持歌单原序兜底（稳定排序 + 原始 index）。
- **为什么**：还原「按专辑时间线听一遍」的听感，这是用户原始诉求。稳定排序 + 记录原始 index 作最终兜底，确保任何两首歌都有确定顺序，输出可复现。

### D3 — 无专辑歌曲置尾，专辑查不到不静默丢弃
`al.id` 为 0/空/缺失的歌曲收集到末尾、彼此保持原相对序。某专辑 `publishTime` 查不到（下架/404）时其歌曲保持原相对位置，并 `log()` 提示。
- **为什么**：遵循「不静默丢弃」原则（CLAUDE.md）。置尾而非报错，保证大歌单里个别脏数据不阻断整体重排。

### D4 — 只改顺序不增删 + 写回前二次一致性校验
排序器出参前校验：输出 song_id 集合 == 输入集合，不等则报错（防算法 bug 吞歌）。写回路径在真正调端点前**重新 `playlist tracks` 拉一次**，比对 song_id 集合与排序时是否一致；不一致（歌单被外部改动）则拒绝写回并输出 diff。
- **为什么**：重排是「全量覆盖顺序」的高危写操作，一旦集合错位可能丢歌。两道校验（排序器自检 + 写回前重校）把「只改顺序」变成硬约束。
- **权衡**：写回前多一次读请求，可接受（换数据安全）。

### D5 — 大歌单并发拉 album publishTime + 缓存
`playlist tracks` 只有 `al.id`/`cd`/`no`，无 `publishTime`（专辑级字段）。收集 distinct `al.id`，并发调 `album get` 拉 `publishTime`，复用 Phase 1 `song get --fields` 的并发模式；同专辑只查一次。
- **为什么**：陈奕迅2 场景 108 首 / 43 专辑 → 43 次 `album get`，串行慢，并发后可接受。
- **备选**：从 `playlist/track/all` 一次拿全 —— 上游 tracks 响应不含专辑发布时间，无法避免专辑级查询。

### D6 — 五命令全部复用 Phase 2 安全模型，零新门控
沿用 `addWriteFlags`（挂 `--confirm`/`--dry-run`）、`guardWrite`（返回 dryRun 布尔或拒绝错误）、`renderMutation`（输出带 `mutating`/`dry_run`）。本 change 不新增任何安全 flag 或错误码。
- **为什么**：Phase 2 已定契约，reorder 类命令只是新的写动作，安全语义完全一致。保持 Agent 面对所有写命令行为一致。

### D7 — 端点先 demo 实测，查不到则降级 dry-run
实测确认端点（2026-07-09，上游 `http://localhost:3000`，Enhanced fork = `neteasecloudmusicapienhanced/api-enhanced`，登录态服务端保管 uid <your-uid>）：
| 命令 | 端点 | 参数 | 实测状态 |
|------|------|------|---------|
| reorder-songs 写回 | `POST /song/order/update` | `pid` + `ids`（**JSON 数值数组** `[id1,id2,...]`，逗号分隔字符串会被 netease 拒为「传入的歌曲ID错误」） | ✓ 可用（200；实测 reorder 后重读顺序与传入一致） |
| reorder（歌单间） | `POST /playlist/order/update` | `ids`（**JSON 数组**形式 `[id1,id2,...]`，逗号分隔报「请求参数错误」） | ✓ 可用（200） |
| rename | `POST /playlist/name/update` | `id` + `name` | ✓ 可用（200，实测改名生效） |
| set-desc | `POST /playlist/desc/update` | `id` + `desc` | ✓ 可用（200；注：query 传中文须 URL-encode，否则 URL 畸形报 HTTP 400，client 用 PostForm 自动编码） |
| set-tags | `POST /playlist/tags/update` | `id` + `tags`（逗号分隔） | ✓ 可用（200；同 set-desc 编码注意） |
- **为什么**：上游端点本仓库从未验证，路径/参数名易错。demo 实测是 apply 的前置任务（tasks §1）。
- **降级**：五条写命令端点均实测可用，无降级。reorder-songs 与 reorder 的 `ids` 参数均须 JSON 数组形式（逗号分隔会被 netease 拒），client 层统一处理。
- **副作用处理**：实测 reorder（歌单间）时曾用 3-id 部分列表真实改动用户歌单顺序，已用完整 58-id JSON 数组写回还原原始顺序。后续 §7 验证 reorder/reorder-songs --confirm 均在一次性测试歌单上完成，验证后清理，未扰动用户真实歌单。

## Risks / Trade-offs

- [上游端点未验证] → apply 前强制 demo 实测（tasks §1 前置）。**实测五条写端点均可用**，无需降级；关键陷阱是 reorder-songs/reorder 的 `ids` 须 JSON 数组（逗号分隔被拒）。
- [reorder-songs 是全量覆盖顺序的高危写] → D4 两道集合一致性校验（排序器自检 + 写回前重校）。
- [大歌单性能：43+ 次 album get] → D5 并发 + 同专辑缓存；更大歌单（数百专辑）后续可分批。实测 `/album` 并发触发瞬态 405，已限并发 3 + 退避重试。
- [歌单排序期间被外部改动] → D4 写回前重校拒绝并输出 diff，由 Agent 决定是否重跑。
- [`reorder`（歌单间）端点存疑] → 实测可用（`ids` JSON 数组）。Agent 价值有限但功能完整保留。
- [登录态] → 写操作未登录返回 `NOT_LOGGED_IN`（复用现有错误映射）。
- [写后读端点严重缓存] → reorder-songs 写回后 `/playlist/track/all`、`/playlist/detail` 缓存延迟，顺序验证需等待数秒；写是否生效以写端点 200 为准（与 Phase 2 同款限制）。

## Open Questions（apply §1 实测后已全部解决）

- reorder-songs 与 reorder（歌单间）是否共用同一上游 `order/update` 端点、靠参数区分？—— **否**。reorder-songs 走 `/song/order/update`，reorder 走 `/playlist/order/update`（`/api/playlist/order/update`）。两者不同端点，但**参数陷阱一致**：`ids` 均须 JSON 数组形式，逗号分隔字符串会被 netease 拒（reorder-songs 报「传入的歌曲ID错误」，reorder 报「请求参数错误」）。两者均实测可用。
- 元数据编辑上游是三个独立端点还是一个 `/playlist/update` 聚合端点？—— **三个独立端点** `/playlist/name|desc|tags/update`（参数各为 `id+name`/`id+desc`/`id+tags`）。三端点实测均可用（200，client 用 PostForm 自动 URL-encode；query 传中文不编码会误报 HTTP 400）。client 层按三方法实现。
- 上游对 `tracks` 参数的 song_id 列表长度是否有上限（100+ 首歌单）？—— reorder-songs 用 JSON 数组传陈奕迅2 全量 108 id，200 成功，无上限问题。reorder（歌单间）实测传 58 id JSON 数组正常。
