## 1. account 只读命令：最近播放与播放排行

- [x] 1.1 client `internal/client/account.go`：新增 `RecentSongs(limit)` 调 `/record/recent/song`；`UserRecord(uid, type)` 调 `/user/record`（type 1/0），uid 取自登录账号
- [x] 1.2 transform `internal/transform/account.go`：`RecentSongs` 从 `data.list[].data` 归一 song（新版结构），附外层 `playTime` → `played_at`（绝对毫秒），id 转 string
- [x] 1.3 transform：`UserRecord` 从顶层 `weekData`/`allData` 归一 `{play_count, score, song}`，song 用新版适配器
- [x] 1.4 cmd `cmd/account.go`：注册 `account recent`（`--limit`，客户端截断，勿依赖上游 limit）与 `account record`（`--type week|all`，默认 week），支持 `--raw`
- [x] 1.5 单测：transform 覆盖 recent 的 `item.data` 嵌套与 `played_at` 换算、record 的双榜归一与 id 转 string

## 2. account 只读命令：收藏专辑与收藏歌手

- [x] 2.1 client：新增 `AlbumSublist(limit, offset)` 调 `/album/sublist`；`ArtistSublist(limit, offset)` 调 `/artist/sublist`
- [x] 2.2 transform：收藏专辑归一 `{id,name,artists,track_count(size),sub_time}`，`artists` 旧版对象瘦身；收藏歌手归一 `{id,name,music_size,album_size}`
- [x] 2.3 cmd：注册 `account albums`、`account artists`（`--limit`/`--offset`/`--raw`），列表附既有 `page` 分页元信息（含上游 `count`/`hasMore`）
- [x] 2.4 实现前复测：找有收藏歌手时机 curl `/artist/sublist` 拿非空样本坐实歌手字段；`account artists` 字段与 `artist get` 对齐
- [x] 2.5 单测：transform 覆盖专辑 artists 瘦身与 id 转 string、歌手空账号（count=0）返回空数组

## 3. artist similar 只读命令

- [x] 3.1 client `internal/client/artist.go`：新增 `SimiArtist(id)` 调 `/simi/artist?id=`
- [x] 3.2 transform `internal/transform/artist.go`：归一 `artists[]`（旧版歌手结构瘦身，去 img1v1/picId），id 转 string，保留可用的 `alg`
- [x] 3.3 cmd `cmd/artist.go`：注册 `artist similar`（`--id` 必选，缺失报 INVALID_ARGUMENT），支持 `--raw`
- [x] 3.4 单测：transform 覆盖旧版歌手瘦身与 id 转 string

## 4. discover 负反馈写命令（新能力 discover-write）

- [x] 4.1 client `internal/client/discover.go`：新增 `Dislike(id)` 调 `/recommend/songs/dislike`、`FmTrash(id)` 调 `/fm_trash`，均 `setNoCache`
- [x] 4.2 client：识别 dislike 的 HTTP/业务码 432「今日暂无更多推荐」，返回携带上游 message 的语义错误（非 UPSTREAM_ERROR）
- [x] 4.3 transform `internal/transform/discover.go`：dislike 成功 `data`（替补歌，旧版结构）归一为 song 精简对象，保留 `position`；fm_trash 归一 `{id, songs?, count}`
- [x] 4.4 cmd `cmd/discover.go`：注册 `discover dislike`、`discover fm-trash`，`addWriteFlags` + `guardWrite` + `renderMutation`（打 mutating/dry_run），`--id` 缺失报 INVALID_ARGUMENT
- [x] 4.5 实现阶段实测：对今日日推现存 id 打 dislike 坐实成功结构与 position；fm-trash 打一发确认 `{songs,count,code}`
- [x] 4.6 单测：transform 覆盖 dislike 替补歌旧版归一；client 覆盖 432 语义错误映射

## 5. 文档手册与收尾

- [x] 5.1 编写 `docs/` 《网易云音乐每日推荐 skill 建议手册》：数据底座命令清单、画像→候选→过滤→理由编排流程、字段契约、实测陷阱与写安全注意事项，供同事在 CLI 之外实施
- [x] 5.2 更新 `README.md` 命令清单，补入 5 只读 + 2 写命令
- [x] 5.3 `openspec validate recommendation-data-foundation --strict` 通过；`go build ./...` 与 `go test ./...` 通过
