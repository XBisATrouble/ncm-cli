## Context

ncm-cli 是面向 Agent（非人类）的网易云音乐 CLI，定位纯信息层：把上游 NeteaseCloudMusicApi Enhanced（`http://localhost:3000`，~100+ 端点）转换为瘦身、可串联的结构化 JSON。这是项目首个 change，Phase 1 目标是打通**完整只读链路**并落地交付骨架，为 Phase 2+ 的写操作（歌单增删/重排/云盘）建立地基。

ROADMAP 已定稿命令范式（gh 式 `<resource> <action>`）与 Phase 1 JSON 契约（id→string、`fee` 语义化、`duration_ms`、`{data}`/`{error}` 包裹）。本设计在此之上确定：技术选型、分层架构、上游端点映射（已实测）、错误分类与转换约定。

**上游已实测**（`http://localhost:3000`，登录态由服务端保管，实测账号 <nickname>/<your-uid> 已登录），端点与字段结构见下方 Decisions。

## Goals / Non-Goals

**Goals:**
- 确立三层架构（cmd → client → transform）与目录结构，使 Phase 2+ 命令可零成本挂接。
- 落地统一输出契约 `{data}`/`{error}` + 机器可读 `code` + exit code，以及全局 `--raw`/`--fields` 语义。
- 固化 Phase 1 全部只读命令到上游端点的映射（已实测验证）。
- 落地公共转换约定：id→string、`fee` 魔数→语义值、`expi`(秒)→`expire_at`(绝对时间戳)。

**Non-Goals:**
- 任何写操作（`mutating`/`--confirm` 安全模型留待 Phase 2）。
- cookie/登录态管理（服务端负责）、配置文件（base URL 先写死）。
- 播放器、社交/评论/MV/视频/电台、云盘。
- 上游分页的完整封装策略（Phase 1 透传 `limit`/`offset` 即可）。

## Decisions

### D1: CLI 框架用 spf13/cobra

gh/kubectl/docker 同源，子命令/flag/分层 help 最成熟，天然支持 `<resource> <action>` 归属结构与资源专属动作（`song similar`/后续 `playlist reorder`）。备选 urfave/cli（资源专属子命令分层不如 cobra 自然）、标准库 flag（多级路由需手写，成本高）——均弃。

### D2: 三层架构

- **cmd 层**（`cmd/`）：cobra 命令定义，只负责解析 flag、调 client、把结果交给 transform、按契约输出。每个资源一个文件（`cmd/song.go` 等）。
- **client 层**（`internal/client/`）：封装对上游的 HTTP 调用，一个方法对应一个上游端点，返回上游原始 JSON（`map`/结构体）。base URL 写死此层。
- **transform 层**（`internal/transform/`）：上游原始结构 → Phase 1 瘦身 schema，承载所有转换约定（id→string、fee 语义化、expire_at）。
- **输出层**（`internal/output/`）：统一 `{data}`/`{error}` 包裹、exit code、`--raw` 分支（`--raw` 直接吐 client 层原始 JSON，跳过 transform）。

理由：Agent 关心的是稳定的对外契约，transform 层集中隔离上游字段变动；`--raw` 走 client 直出，保证全量逃生通道。

### D3: 上游端点映射（已实测）

| 命令 | 上游端点 | 取数路径 |
|------|----------|----------|
| `song get`(detail) | `/song/detail?ids=` | `songs[]` |
| `song get --fields url` | `/song/url/v1?id=&level=standard` | `data[]`（`expi` 秒） |
| `song get --fields lyric` | `/lyric?id=` | `lrc.lyric` / `tlyric.lyric` |
| `song get --fields lyric-word` | `/lyric/new?id=` | `yrc.lyric` |
| `song similar` | `/simi/song?id=` | `songs[]` |
| `search` | `/cloudsearch?keywords=&limit=&offset=` | `result.songs[]` |
| `search suggest` | `/search/suggest?keywords=` | `result.{songs,artists,albums}` |
| `artist get` | `/artist/detail?id=` | `data.artist`（`albumSize/musicSize/mvSize`） |
| `artist hot-songs` | `/artist/top/song?id=` | `songs[]` |
| `artist all-songs` | `/artist/songs?id=&limit=&offset=` | `songs[]` |
| `artist albums` | `/artist/album?id=&limit=&offset=` | `hotAlbums[]` |
| `album get` | `/album?id=` | `album` + `songs[]` |
| `album new` | `/album/new?limit=&offset=` | `albums[]` |
| `discover daily-songs` | `/recommend/songs` | `data.dailySongs[]` |
| `discover daily-playlists` | `/recommend/resource` | `recommend[]` |
| `discover fm` | `/personal_fm` | `data[]` |
| `discover new-songs` | `/personalized/newsong` | `result[].song` |
| `discover toplist` | `/toplist` | `list[]` |
| `playlist list` | `/user/playlist?uid=&limit=&offset=` | `playlist[]`（`specialType`/`creator`） |
| `playlist get` | `/playlist/detail?id=` | `playlist` |
| `playlist tracks` | `/playlist/track/all?id=&limit=&offset=` | `songs[]` |
| `account status` | `/login/status` | `data.profile` |
| `account detail` | `/user/account` | `account`/`profile` |
| `like list` | `/likelist?uid=` | `ids[]` |

### D4: `--fields` 合并交付

`song get --fields detail,url,lyric,lyric-word` 一次命令内并发调用上游多个端点，合并进单个 song 对象返回，减少 Agent 往返。默认 `detail`；`url`（20 分钟时效）、`lyric`（占上下文）、`lyric-word`（体量大）按需加。字段名与端点一一映射，未知字段名报 `INVALID_ARGUMENT`。

### D5: 转换约定（transform 层统一实现）

- **id→string**：所有 id（大整数，如 `109951166209276274`）转字符串，避免 jq/JS 精度丢失。
- **`fee` 语义化**：`0→free`、`1→vip`、`4→paid`、`8→nonmember`（原始魔数不暴露）。
- **时长**：上游 `dt`/`duration`/`time` → `duration_ms`，保留原生毫秒。
- **`expire_at`**：`url` 的 `expi`（相对秒）+ 请求时刻 → 绝对 Unix 秒时间戳。
- **`is_own`**：`playlist` 的 `creator.userId == 当前登录 userId`（或 `specialType==5` 为红心歌单）判归属。
- **creator 归一**：`creator.{userId,nickname}` → `creator.{id,name}`。

### D6: 错误分类与契约

client 层区分上游错误，output 层映射为机器可读 `code` + 非零 exit code：

| code | 触发 | exit |
|------|------|------|
| `NOT_LOGGED_IN` | 上游 `code==301` 或需登录端点未登录 | 1 |
| `NOT_FOUND` | 目标 id 不存在（空结果） | 1 |
| `INVALID_ARGUMENT` | flag 缺失/非法（如未知 `--fields`） | 2 |
| `UPSTREAM_ERROR` | 上游非 200 / 网络失败 / 解析失败 | 3 |

成功 `{ "data": <payload> }` exit 0；失败 `{ "error": { "code","message","hint"? } }`。

## Risks / Trade-offs

- **[上游字段漂移]** → transform 层集中隔离，字段变动只改一处；`--raw` 提供全量逃生通道，Agent 不至于被瘦身卡死。
- **[base URL 写死]** → Phase 1 明确接受；后续如需多环境，抽为 client 层常量/环境变量即可，不影响上层。
- **[`--fields` 并发调多端点部分失败]** → 采用「部分成功」策略：成功字段进 `data`，失败字段在对象内标注（而非整条命令失败），保证 Agent 拿到尽可能多的信息；若全部失败才返回 `error`。
- **[登录态依赖服务端]** → 需登录端点（like/playlist list/account/日推/FM）在未登录时统一返回 `NOT_LOGGED_IN` + `hint`，让 Agent 可分支处理。
- **[`song similar` 上游字段是旧版结构]**（`artists`/`album`/`duration` 而非 `ar`/`al`/`dt`）→ transform 层对 similar 单独适配，对外仍归一为标准 song schema。
