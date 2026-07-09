## 1. 项目脚手架

- [x] 1.1 初始化 Go module（`go mod init`），引入 spf13/cobra 依赖
- [x] 1.2 建立目录结构：`cmd/`、`internal/client/`、`internal/transform/`、`internal/output/`、`main.go`
- [x] 1.3 实现 cobra root 命令（`ncm-cli`），注册全局 `--raw` 持久化 flag

## 2. 公共基础层

- [x] 2.1 client 层：实现 HTTP 客户端封装（base URL 写死 `http://localhost:3000`、GET 调用、JSON 解析、上游 code 提取）
- [x] 2.2 output 层：实现 `{data}`/`{error}` 包裹、`code`→exit code 映射（`NOT_LOGGED_IN`=1/`NOT_FOUND`=1/`INVALID_ARGUMENT`=2/`UPSTREAM_ERROR`=3）、`--raw` 直出分支
- [x] 2.3 transform 层：实现公共转换工具（id→string、`fee` 魔数→语义值、`duration_ms` 归一、`expire_at` 由 `expi`+now 换算、creator 归一）
- [x] 2.4 transform 层：实现标准 song 精简对象转换器（含 `song similar` 旧版字段结构适配）

## 3. song 命令

- [x] 3.1 client：`/song/detail`、`/song/url/v1`、`/lyric`、`/lyric/new`、`/simi/song`
- [x] 3.2 cmd `song get`：`--id`（多值）、`--fields detail,url,lyric,lyric-word`，并发拉取 + 合并交付 + 部分成功策略
- [x] 3.3 cmd `song similar`：`--id`，归一为标准 song schema
- [x] 3.4 transform：url→`{id,url,br,size,expire_at}`、lyric→`{lyric,has_translation,translation?}`、lyric-word→`{yrc}`

## 4. search 命令

- [x] 4.1 client：`/cloudsearch`、`/search/suggest`
- [x] 4.2 cmd `search`：`--keywords`、`--limit`、`--offset`，返回 song 精简数组
- [x] 4.3 cmd `search suggest`：`--keywords`，返回 `{songs,artists,albums}`

## 5. artist 命令

- [x] 5.1 client：`/artist/detail`、`/artist/top/song`、`/artist/songs`、`/artist/album`
- [x] 5.2 cmd `artist get`：`--id`，返回 `{id,name,alias,album_count,mv_count}`
- [x] 5.3 cmd `artist hot-songs` / `all-songs`（`--limit`/`--offset`）：返回 song 精简数组
- [x] 5.4 cmd `artist albums`：`--id`、`--limit`/`--offset`，返回专辑精简数组
- [x] 5.5 transform：artist 精简对象、album 精简对象转换器

## 6. album 命令

- [x] 6.1 client：`/album`、`/album/new`
- [x] 6.2 cmd `album get`：`--id`，返回专辑精简对象含 `tracks`
- [x] 6.3 cmd `album new`：`--limit`/`--offset`，返回专辑精简数组

## 7. discover 命令

- [x] 7.1 client：`/recommend/songs`、`/recommend/resource`、`/personal_fm`、`/personalized/newsong`、`/toplist`
- [x] 7.2 cmd `discover daily-songs` / `fm` / `new-songs`：返回 song 精简数组
- [x] 7.3 cmd `discover daily-playlists`：返回歌单精简数组
- [x] 7.4 cmd `discover toplist`：返回 `{id,name,update_frequency}` 数组
- [x] 7.5 transform：playlist 精简对象、toplist 项转换器

## 8. playlist 命令（读）

- [x] 8.1 client：`/user/playlist`、`/playlist/detail`、`/playlist/track/all`
- [x] 8.2 cmd `playlist list`：`--uid`、`--limit`/`--offset`，含 `is_own`（creator==登录用户 或 specialType==5）
- [x] 8.3 cmd `playlist get`：`--id`，返回歌单精简对象
- [x] 8.4 cmd `playlist tracks`：`--id`、`--limit`/`--offset`，返回 `{tracks:[...]}`

## 9. account 与 like 命令

- [x] 9.1 client：`/login/status`、`/user/account`、`/likelist`
- [x] 9.2 cmd `account status`：返回 `{user_id,nickname}`，未登录→`NOT_LOGGED_IN`
- [x] 9.3 cmd `account detail`：返回 `{user_id,nickname,vip_type,level,playlist_count,follows,followeds}`
- [x] 9.4 cmd `like list`：`--uid`，返回 `{song_ids:[...]}`

## 10. 联调与验证

- [x] 10.1 对每条只读命令跑真实上游（`http://localhost:3000`）验证输出契约
- [x] 10.2 验证错误路径：未登录、id 不存在、非法 `--fields` 各返回正确 `code` 与 exit code
- [x] 10.3 验证 `--raw` 在各命令上直出上游原始 JSON
- [x] 10.4 编写 README，列出全部命令、flag 与 JSON 契约示例
