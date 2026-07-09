## Why

网易云音乐现有开放能力（NeteaseCloudMusicApi Enhanced，~100+ 端点）是给人类前端设计的，字段冗余、id 精度易丢、无统一错误契约，Agent 直接调用成本高且易踩坑。ncm-cli 面向 Agent 提供「API → 结构化瘦身 JSON」的信息层。Phase 1 先打通**完整只读链路**并落地交付骨架，作为后续写操作（歌单增删、重排、云盘）的地基。

## What Changes

- 新增 CLI 交付骨架：`ncm-cli <resource> <action> [flags]`（gh 式），分层为 cmd → client → transform，落地统一 JSON 输出契约与机器可读错误模型。
- 新增只读命令族（Phase 1 范围）：
  - `song`：`get`（`--fields detail,url,lyric,lyric-word` 合并交付）、`similar`
  - `search`：综合搜索 / 搜索建议
  - `artist`：`get` / 热门歌曲 / 全部歌曲 / 专辑
  - `album`：`get`（含内容）/ 新碟上架
  - `discover`：每日推荐（歌/单）/ 私人 FM / 推荐新音乐 / 榜单
  - `playlist`（读）：`list`（用户歌单）/ `get`（详情）/ 全部歌曲
  - `account`（读）：登录状态 / 账号详情
  - `like`（读）：红心歌曲列表（只返 `song_ids`）
- 落地 Phase 1 JSON 契约：id 强制字符串、`fee` 翻译为语义值、时长保留 `duration_ms`、逐字歌词按需分离。
- base URL 写死 `http://localhost:3000`；cookie/登录态由服务端保管，CLI 不管理。

Non-goals（Phase 1 不做）：任何写操作（`"mutating": true` 一律推迟到 Phase 2+）、播放器、社交/评论/MV/视频/电台、云盘。

## Capabilities

### New Capabilities
- `cli-foundation`: CLI 命令范式（gh 式、长选项优先）、分层架构（cmd/client/transform）、统一输出包裹 `{data}`/`{error}`、机器可读错误码与 exit code、`--raw`/`--fields` 通用选项、id→string 与 `fee` 语义化等公共转换约定。
- `song-read`: 歌曲搜索详情、播放地址（`url`，含 `expire_at`）、LRC 歌词、逐字歌词（yrc）、相似歌曲的只读查询与瘦身 schema。
- `search`: 综合搜索与搜索建议，返回可串联下一步命令的精简结果（各类型 id）。
- `artist-read`: 歌手详情、热门 50、全部歌曲、专辑列表的只读查询。
- `album-read`: 专辑详情（含曲目）与新碟上架的只读查询。
- `discover-read`: 每日推荐（歌曲/歌单）、私人 FM、推荐新音乐、榜单的只读查询。
- `playlist-read`: 用户歌单列表、歌单详情、歌单全部歌曲（复用 song schema）的只读查询，含 `is_own` 归属标记。
- `account-read`: 登录状态与账号详情的只读查询。
- `like-read`: 红心歌曲列表（只返 `song_ids`）的只读查询。

### Modified Capabilities
<!-- 无：这是项目首个 change，不存在既有 spec。 -->

## Impact

- 新代码库骨架：Go CLI（cmd 层 / client 层 / transform 层），无既有代码需迁移。
- 外部依赖：NeteaseCloudMusicApi Enhanced（`http://localhost:3000`）作为唯一上游数据源。
- 契约影响：确立 `{data}`/`{error}` 输出与 id→string 等约定，Phase 2+ 所有命令均沿用；后续写操作在此之上叠加 `mutating`/`--confirm` 安全层。
