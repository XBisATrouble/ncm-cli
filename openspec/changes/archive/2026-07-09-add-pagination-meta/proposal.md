## Why

ncm-cli 的 list 类命令（`search`、`playlist list`、`playlist tracks`）已支持 `--limit`/`--offset` 入参透传上游，但返回端把上游的分页上下文（`songCount`/`more`）全部丢弃，Agent 拿到结果后无法判断总条数、是否还有下一页、下一页 offset 是多少——分页成了「断头路」。补齐统一的 `page` 元信息，让 Agent 能据此自驱动翻页，是当前 Agent 友好性最大的短板（实测确认，见 design）。

## What Changes

### 分页元信息输出（**BREAKING**，输出结构变更）

- **修改** `search` 输出：`data` 由裸数组 `[song...]` 改为 `{ "songs":[...], "page":{...} }`；`page.total` 取上游 `result.songCount`
- **修改** `playlist list` 输出：`data` 由裸数组 `[playlist...]` 改为 `{ "playlists":[...], "page":{...} }`；`page.has_more` 取上游顶层 `more`，`page.total` 为 `null`（端点无总数）
- **修改** `playlist tracks` 输出：`data` 由 `{ "tracks":[...] }` 扩为 `{ "tracks":[...], "page":{...} }`；`page.total` 为 `null`（`/playlist/track/all` 端点无 total 字段，总数归 `playlist get` 的 `track_count`），`page.has_more` 由 `returned == limit` 推断
- **新增** 统一 `page` 子对象契约：`{ "limit", "offset", "total"(可空), "has_more", "next_offset" }`，由 `cli-foundation` 承载，三个分页命令共享
- **不变**：client 层（`limit`/`offset` 已透传，`setPage` 不动）、单资源命令（`song get`/`album get`/`playlist get` 不引入 `page`）、不新增 `--page-all`

### 三层分工

- **client**：不动（`setPage` 已透传 `limit`/`offset`，分页上下文已在 raw 响应中）
- **transform**：保留上游分页上下文——`SongsFromSearch` 保留 `songCount`、`PlaylistsFromUser` 保留 `more`、`TracksFromPlaylist` 保留返回条数
- **cmd**：list 类命令在 `Render` 时包裹 `page` 子对象，按端点各自的取数规则填充

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `cli-foundation`：新增「分页元信息输出」Requirement，定义统一 `page` 子对象契约与各字段语义（`total` 可空、`has_more`/`next_offset` 推导规则），作为所有分页类命令共享的交付基础
- `search`：修改「综合搜索」Requirement，输出由裸数组改为 `{songs, page}` 对象，`page.total` 取 `songCount`
- `playlist-read`：修改「用户歌单列表」与「歌单全部歌曲」Requirement，输出加 `page` 子对象；前者 `has_more` 取上游 `more`、`total` 为空，后者 `has_more` 由 `returned==limit` 推断、`total` 为空

## Impact

### 受影响 spec

- `cli-foundation/spec.md`：新增「分页元信息输出」Requirement
- `search/spec.md`：修改「综合搜索」Requirement（输出结构 + 分页 Scenario）
- `playlist-read/spec.md`：修改「用户歌单列表」「歌单全部歌曲」Requirement

### 受影响代码模块

- `internal/transform/search.go`：`SongsFromSearch` 保留 `songCount`，返回歌曲与总数
- `internal/transform/playlist.go`：`PlaylistsFromUser` 保留 `more`；`TracksFromPlaylist` 维持返回歌曲（条数由 cmd 层据数组长度推断）
- `cmd/search.go`：`Render` 包裹 `{songs, page}`
- `cmd/playlist.go`：`playlistListCmd` / `playlistTracksCmd` 的 `Render` 包裹 `{playlists, page}` / `{tracks, page}`
- `internal/output/render.go`（可选）：新增 `page` 构造辅助函数，集中 `has_more`/`next_offset` 推导，避免三处 cmd 重复

### 用户可见的破坏性变更

- 任何按旧结构（`data` 为裸数组）解析 `search` / `playlist list` 的 Agent 工作流需改为读 `data.songs` / `data.playlists` 并消费 `data.page`
- `playlist tracks` 的 `data.tracks` 路径不变，仅新增 `data.page` 字段（向后兼容）

### 不影响

- client 层、写命令、单资源读命令、`--raw` 行为、错误码体系
