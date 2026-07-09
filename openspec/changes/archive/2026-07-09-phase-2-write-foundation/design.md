## Context

Phase 1 交付了完整只读链路：`cmd → client(Get) → transform → output({data}/{error})`，输出契约已定稿（id 一律 string、机器可读 code、四类 exit code）。但所有写操作尚未落地，而写操作是 ncm-cli「整理型 Agent」定位的核心价值。ROADMAP 把「写操作安全模型的具体形态」明确列为 Phase 2 开始前须敲定的待定项，且 Phase 3 的 `playlist-reorder-songs` 已声明依赖本模型。本 change 需在**不破坏 Phase 1 契约**的前提下，把安全模型与首批写命令一次立起。

约束：
- 面向 Agent，非人类交互——不能用交互式 y/n 弹窗（Agent 无法回车会永久阻塞）。
- 零新第三方依赖（cobra + 标准库）。
- 登录态由上游 NeteaseCloudMusicApi Enhanced 服务端保管，CLI 不管理 cookie。
- 上游写端点的具体路径/参数本 change 不实测（propose 阶段约定），标注为待确认，apply 阶段核对。

## Goals / Non-Goals

**Goals:**
- 定义一套跨所有写命令通用的副作用安全模型：`mutating` 输出标记 + `--confirm` 预声明 + `--dry-run` 预览。
- client 层获得写请求能力（`Post`），复用 Phase 1 的响应解析与错误映射。
- 落地 playlist `create/delete/add-song/remove-song` 与 like `like/unlike` 六个写命令。
- 保证安全模型对 Phase 3 重排够用（重排也是「拿一批 song_id 写回歌单」，与 add/remove-song 同形）。

**Non-Goals:**
- 不实测联调上游写端点（apply 阶段做）。
- 不做 like 垃圾桶、云盘、签到/打卡、歌单改名/描述/标签、重排（后续 Phase）。
- 不引入配置文件 / viper / 交互式确认。

## Decisions

### D1：安全模型 = `--confirm` 预声明 + `--dry-run` 预览（不用交互确认）

写命令的执行门控分三态：
- **默认（无 flag）**：拒绝执行，返回 `INVALID_ARGUMENT` + hint「写操作需显式 --confirm，或用 --dry-run 预览」。防止 Agent 误触。
- **`--dry-run`**：不发写请求、不需 `--confirm`，回显「将要执行的操作」（命令名、目标 id、涉及的 song_ids 等），输出仍是 `{data:{...,"mutating":false,"dry_run":true}}`。供 Agent 预览与自查。
- **`--confirm`**：真正发写请求，成功输出 `{data:{...,"mutating":true}}`。

`--confirm` 与 `--dry-run` 同时给时，`--dry-run` 优先（预览语义更安全）。

*备选*：交互式 y/n 弹窗——否决，Agent 无法回车会卡死。*备选*：无门控直接写——否决，Agent 批量调用时误触代价高（删歌单不可逆）。

### D2：`mutating` 标记放在 `data` 内，不改 envelope

Phase 1 envelope 是 `{data}/{error}` 两态。写标记作为 `data` 内的字段（`data.mutating: true`），而非新增顶层键。好处：不破坏 Phase 1 已有解析；Agent 用 `.data.mutating` 单点判断副作用；只读命令天然无此字段（等价 false）。dry-run 时 `mutating:false` + `dry_run:true` 明确区分「没真写」。

*备选*：顶层 `{data, mutating}`——否决，改动 envelope 影响所有 Phase 1 命令的既有约定。

### D3：client 新增 `Post`，与 `Get` 对称

NeteaseCloudMusicApi 的写端点多用 POST（部分兼容 GET+query，但 POST 更稳）。新增 `Post(path string, form url.Values)`，以 `application/x-www-form-urlencoded` 提交，**完全复用** `Get` 的响应处理：HTTP 状态码判断、`code 301/302 → NOT_LOGGED_IN`、非法 JSON → `UPSTREAM_ERROR`。抽出公共响应解析函数 `parseResp(body, statusCode)` 供 `Get`/`Post` 共享，避免重复。

*备选*：写操作继续用 `Get`——多数网易写端点确实兼容 query，但 POST 是更正确的语义且避免长 id 列表撑爆 URL（add-song 可能几十上百 id）。

### D4：写命令公共辅助集中在 cmd 层

在 `cmd/root.go`（或新增 `cmd/write.go`）提供：
- `addWriteFlags(cmd)`：统一注册 `--confirm` / `--dry-run`。
- `guardWrite(cmd) (dryRun bool, err *output.Error)`：校验门控三态，未带任一 flag 时返回 `INVALID_ARGUMENT`。
- `renderMutation(dryRun bool, payload map[string]any)`：给 payload 注入 `mutating`/`dry_run` 后走 `output.Render`。

各写命令只写「校验参数 → guardWrite → (dry-run 则渲染预览) → client.Post → renderMutation」骨架，安全语义不散落。

### D5：上游写端点映射（apply 阶段实测核对完成）

apply 阶段以最小副作用命令实测核对（2026-07-09，账号 <nickname> / uid <your-uid>）。候选路径/参数全部正确，**但 unlike 行为与候选不符**，已修正实现。最终映射：

| 命令 | 端点 | 方法 | 关键参数 | 实测结论 |
|------|------|------|---------|---------|
| `playlist create` | `/playlist/create` | POST | `name` | ✓ 响应顶层 `id` 与 `playlist.id` 均含新歌单 id |
| `playlist delete` | `/playlist/delete` | POST | `id`（逗号分隔多个） | ✓ 响应 `{"code":200,"data":null}` |
| `playlist add-song` | `/playlist/tracks` | POST | `op=add`、`pid`、`tracks`（逗号分隔） | ✓ 响应被包裹为 `{"status":200,"body":{"code":200,"count":N}}` |
| `playlist remove-song` | `/playlist/tracks` | POST | `op=del`、`pid`、`tracks` | ✓ 同上包裹结构 |
| `like`（喜欢） | `/like` | POST | `id`、`like=true` | ✓ 加入红心歌单生效，响应 `{"code":200,"songs":[],"playlistId":<红心歌单id>}` |
| `unlike`（取消喜欢） | `/playlist/tracks` | POST | `op=del`、`pid`（红心歌单）、`tracks` | ⚠ **偏离候选**：`/like?like=false` 返回 200 但不真正移除歌曲；改用 `op=del` 移出红心歌单（pid 由 `/user/playlist` 的 `specialType==5` 定位） |

**实测发现的关键陷阱（非显然）**：
1. **上游对写端点激进缓存**：`/like`、`/playlist/tracks` 等不带 `timestamp` 时响应（甚至执行）会 stale。所有写请求必须带 `timestamp`（`setNoCache` 注入 `time.Now().UnixMilli()`），且 timestamp 必须每次唯一（复用过的值会命中缓存返回 stale 错误码）。
2. **`/playlist/tracks` 响应包裹**：实际 code 在 `body.code`（非顶层），由 `ensureTracksOK` 单独处理；`op=add` 重复返回 `body.code=502`「歌单内歌曲重复」。
3. **`/like?like=false` 失效**：返回 `code:200` 但歌曲仍在红心歌单，多次实测（含间隔 10s、带 timestamp）均不生效。`unlike` 改走 `op=del` 后稳定移除（经 `op=add` 探测 200 + `playlist/detail` count 1823 双重确认）。
4. **`/likelist`、`/playlist/track/all`、`/playlist/detail` 读端点严重缓存**，不可用于写后即时验证；写是否生效以写端点自身响应（`op=add` 502/200、`op=del` count）为准。

### D6：id 输入校验与输出 string 化

写命令的 `--id`/`--pid`/`--song-ids` 入参为 string（沿用「id 一律 string」）。输出中回显的 id 同样保持 string。参数缺失走 `INVALID_ARGUMENT`。

## Risks / Trade-offs

- **上游写端点路径/参数与候选不符** → apply 阶段先用 `--dry-run` 逻辑核对，再实测一条 `like`（副作用最小、可自愈：like 后 unlike 复原），确认端点契约后再推广到 playlist 系列。design 已把端点标为待确认，不阻塞 propose。
- **写操作不可逆（delete 歌单）** → `--confirm` 门控 + `--dry-run` 预览双保险；delete 的 hint 额外强调不可恢复。
- **`--dry-run` 与真实执行逻辑漂移**（预览到的和实际写的不一致）→ 参数拼装（form 构造）在 dry-run 与真实路径共用同一函数，只在「是否发 Post」处分叉，杜绝两套逻辑。
- **登录态失效** → 复用 Phase 1 `code 301/302 → NOT_LOGGED_IN` 映射，写命令无需额外处理。
- **部分成功语义**（add-song 传多个 id，部分失败）→ 本 change 按上游返回整体成败处理，不做逐 id 部分成功；若上游返回逐条结果，透传在 `data` 内留待后续细化（不在本 change 展开）。

## Open Questions

- 上游写端点确切路径/参数名（D5 表格）——apply 阶段以最小副作用命令（like/unlike）实测核对后落定。
- `playlist create` 是否需要额外 `type`/`privacy` 参数、返回体是否含新歌单 id——待实测；若含则在输出回显新 `id`（对 Agent 串联下一步有用）。
- add-song 是否有单次 id 数量上限——若有，超限时是否自动分批（本 change 倾向不自动分批，超限直接报错让调用方拆，保持命令可预测）。
