## 1. output 层：分页推导辅助

- [x] 1.1 在 `internal/output/render.go` 新增 `Page` 构造辅助 `BuildPage(limit, offset, returned int, total *int64, hasMore bool) map[string]any`，集中 `next_offset = offset + returned` 计算与字段组装，输出 `{limit, offset, total, has_more, next_offset}`；`total` 为 nil 指针时序列化为 `null`
- [x] 1.2 为 `BuildPage` 补单测：覆盖 total 有值/无值、has_more 真假、next_offset 计算、整数倍边界

## 2. transform 层：保留上游分页上下文

- [x] 2.1 修改 `internal/transform/search.go` 的 `SongsFromSearch`：保留上游 `result.songCount`，签名改为 `(songs []Song, total *int64, err *output.Error)`；`songCount` 存在→`&值`（含 0=无结果），缺失→`nil`（序列化为 `null`）。〔apply 时按 cli-foundation spec 降级 scenario，由原稿 `total int64` 调整为 `*int64`，以区分「无结果(0)」与「字段缺失(null)」〕
- [x] 2.2 修改 `internal/transform/playlist.go` 的 `PlaylistsFromUser`：保留上游顶层 `more` 布尔，签名改为 `(playlists []PlaylistBrief, hasMore bool, err *output.Error)`；`more` 缺失时回退 `false`（limit+1 模式 `returned==limit` 恒真不可用，design D3）
- [x] 2.3 `TracksFromPlaylist` 签名不变（条数由 cmd 层从 `len(songs)` 取）
- [x] 2.4 更新受影响的 transform 单测，覆盖 songCount/more 保留与缺失降级

## 3. cmd 层：list 命令包裹 page

- [x] 3.1 修改 `cmd/search.go`：`SongsFromSearch` 拿到 `total` 后，`hasMore = total!=nil ? offset+len<*total : len==limit`；`Render` 输出 `{"songs":..., "page": BuildPage(limit, offset, len(songs), total, hasMore)}`；`--raw` 分流不变
- [x] 3.2 修改 `cmd/playlist.go` 的 `playlistListCmd`：`PlaylistsFromUser` 拿到 `hasMore` 后，`Render` 输出 `{"playlists":..., "page": BuildPage(playlistLimit, playlistOffset, len(list), nil, hasMore)}`（total 为 nil）
- [x] 3.3 修改 `cmd/playlist.go` 的 `playlistTracksCmd`：`Render` 输出 `{"tracks":..., "page": BuildPage(playlistLimit, playlistOffset, len(songs), nil, len(songs)==playlistLimit)}`（total 为 nil，has_more 由 returned==limit 推断）
- [x] 3.4 确认 `--raw` 路径在三个命令均直出上游原始 JSON、不包裹 `page`（现有 `RenderRaw` 行为，未改）

## 4. 实测验证（上游 http://106.54.246.136:3000）

- [x] 4.1 `ncm-cli search --keywords 周杰伦 --limit 3 --offset 0`：`page.total=272`（上游波动，原期望 271）、`has_more=true`、`next_offset=3`、`songs` 长度 3 ✓
- [x] 4.2 `ncm-cli search --keywords 周杰伦 --limit 3 --offset 268`：`has_more=false`（offset+returned=271==total，returned==limit 但末页无更多）✓
- [x] 4.3 `ncm-cli playlist tracks --id 3778678 --limit 3 --offset 0`：`page.total=null`、`has_more=true`（returned==3）、`next_offset=3` ✓
- [x] 4.4 `ncm-cli playlist tracks --id 3778678 --limit 3 --offset 198`：末页 `has_more=false`（returned=2<3）、`next_offset=200` ✓
- [x] 4.5 `ncm-cli playlist tracks --id 3778678 --limit 3 --offset 200`：`tracks=[]`、`has_more=false`、exit 0 ✓
- [x] 4.6 `ncm-cli playlist list --uid 32953014 --limit 2 --offset 0`：`page.total=null`、`has_more=true`（上游 more）、`page.limit=2`、`playlists_len=3`（limit+1 模式）✓
- [x] 4.7 三个命令加 `--raw`：直出上游原始 JSON，不含 CLI 构造的 `page`（均 `has("page")==false`）✓

## 5. 回归与契约

- [x] 5.1 `go build ./...` 通过
- [x] 5.2 `go test ./...` 通过（含新增/更新单测）
- [x] 5.3 确认单资源命令（`song get`/`album get`/`playlist get`）输出不含 `page`（均 `has("page")==false`）
- [x] 5.4 README「输出契约」小节更新：说明 list 类命令输出 `{<资源>:[...], page:{...}}` 结构与 `page` 字段语义
