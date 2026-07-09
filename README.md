# ncm-cli

网易云音乐 CLI，**面向 Agent 使用**（非人类交互）。把上游 [NeteaseCloudMusicApi Enhanced](https://github.com/qier222/NeteaseCloudMusicApi) 转换为瘦身、可串联的结构化 JSON。

## 构建

```bash
go build -o ncm-cli .
```

## 配置上游地址

上游 NeteaseCloudMusicApi Enhanced 实例地址**不写死**，需自行部署后通过以下任一方式指定（flag 优先）：

```bash
ncm-cli --upstream http://your-host:3000 song get --id 123
# 或
export NCM_UPSTREAM=http://your-host:3000
ncm-cli song get --id 123
```

未配置时调用会直接失败并提示设置方式。登录态由上游服务端保管，CLI 不管理 cookie。

## 设计要点

- **命令范式**：`ncm-cli <resource> <action> [flags]`（gh 式，长选项优先，不靠位置参数）
- **三层架构**：`cmd/`（cobra 命令）→ `internal/client/`（上游 HTTP，一方法一端点）→ `internal/transform/`（瘦身转换）；`internal/output/` 负责统一包裹与 exit code

## 输出契约

```
成功: {"data": <payload>}                                                              exit 0
失败: {"error": {"code": <str>, "message": <str>, "hint"?: <str>}}                      exit != 0
```

| error.code        | 触发                       | exit |
|-------------------|----------------------------|------|
| `NOT_LOGGED_IN`   | 需登录的命令在未登录态调用  | 1    |
| `NOT_FOUND`       | 目标 id 不存在             | 1    |
| `INVALID_ARGUMENT`| 必填 flag 缺失或取值非法    | 2    |
| `UPSTREAM_ERROR`  | 上游非 200/网络失败/解析失败 | 3    |

## 全局选项

- `--upstream <url>`：上游 NeteaseCloudMusicApi Enhanced 地址（等价环境变量 `NCM_UPSTREAM`，flag 优先）。未配置时调用直接失败。
- `--raw`：跳过瘦身转换，直出上游原始 JSON（仍包裹在 `{"data":...}` 内）。多端点合并命令（`song get --fields`）按字段分组：`{"data":{"detail":<上游响应>,"url":<上游响应>}}`，per-id 字段（lyric/lyric-word）为 `{"<id>":<上游响应>}`。

## 写操作安全模型

写命令（改动账号数据）遵循统一门控，面向 Agent 非交互：

- **默认拒绝**：写命令未带任何门控 flag 时返回 `INVALID_ARGUMENT`（exit 2），不向上游发写请求。
- `--confirm`：真实执行写操作，成功输出 `data.mutating=true`。
- `--dry-run`：仅预览「将要执行的操作」，不发写请求、不需 `--confirm`，输出 `data.mutating=false` + `dry_run=true`。`--dry-run` 与 `--confirm` 同给时 `--dry-run` 优先。

所有写命令成功输出的 `data` 内带 `"mutating": true`（dry-run 时 `false`），Agent 据此识别「这条命令改动了账号」。只读命令天然无此字段（等价无副作用）。

```
# 预览（不写入）
ncm-cli like like --id 347230 --dry-run
=> {"data":{"id":"347230","liked":true,"mutating":false,"dry_run":true}}

# 真实执行
ncm-cli like like --id 347230 --confirm
=> {"data":{"id":"347230","liked":true,"mutating":true}}
```

## 转换约定（transform 层统一）

- **id 一律字符串**：网易 id 是大整数（如 `109951166209276274`），转字符串避免 jq/JS 精度丢失
- **fee 语义化**：`0→free`、`1→vip`、`4→paid`、`8→nonmember`（原始魔数不暴露）
- **时长 `duration_ms`**：保留上游原生毫秒，不做秒换算
- **`expire_at`**：播放地址的 `expi`（相对秒）+ 请求时刻 → 绝对 Unix 秒时间戳
- **`is_own`**：歌单 `creator.userId == 当前登录用户` 或 `specialType==5`（红心歌单）

## 命令清单

### song

| 命令 | 说明 | flag |
|------|------|------|
| `song get` | 详情/播放地址/歌词合并交付 | `--id`（多值）、`--fields detail,url,lyric,lyric-word`（默认 `detail`） |
| `song similar` | 相似歌曲 | `--id` |

`song get` 单 id 返回对象，多 id 返回数组。附加字段（url/lyric/lyric-word）采用**部分成功**策略：失败字段在对象内标注 `{"error":{...}}`，不拖垮整条命令。

### search

| 命令 | 说明 | flag |
|------|------|------|
| `search` | 综合搜索（返回 song 精简数组） | `--keywords`、`--limit`、`--offset` |
| `search suggest` | 搜索建议（歌曲/歌手/专辑） | `--keywords` |

### artist

| 命令 | 说明 | flag |
|------|------|------|
| `artist get` | 歌手详情 `{id,name,alias,album_count,mv_count}` | `--id` |
| `artist hot-songs` | 热门 50（song 数组） | `--id` |
| `artist all-songs` | 全部歌曲 | `--id`、`--limit`、`--offset` |
| `artist albums` | 专辑列表 | `--id`、`--limit`、`--offset` |

### album

| 命令 | 说明 | flag |
|------|------|------|
| `album get` | 专辑详情（含 `tracks`） | `--id` |
| `album new` | 新碟上架 | `--limit`、`--offset` |

### discover（部分需登录）

| 命令 | 说明 |
|------|------|
| `discover daily-songs` | 每日推荐歌曲（需登录） |
| `discover daily-playlists` | 每日推荐歌单（需登录） |
| `discover fm` | 私人 FM（需登录） |
| `discover new-songs` | 推荐新音乐（`--limit`） |
| `discover toplist` | 榜单列表 |

### playlist（读 + 写）

| 命令 | 说明 | flag |
|------|------|------|
| `playlist list` | 用户歌单列表（含 `is_own`） | `--uid`、`--limit`、`--offset` |
| `playlist get` | 歌单详情 | `--id` |
| `playlist tracks` | 歌单全部歌曲 → `{tracks:[...]}` | `--id`、`--limit`、`--offset` |
| `playlist create` | 新建歌单（写）→ `{id,name}` | `--name`、`--confirm`/`--dry-run` |
| `playlist delete` | 删除歌单（写，不可逆）→ `{deleted_ids}` | `--id`（逗号分隔多个）、`--confirm`/`--dry-run` |
| `playlist add-song` | 向歌单添加歌曲（写）→ `{pid,song_ids}` | `--pid`、`--song-ids`（逗号分隔）、`--confirm`/`--dry-run` |
| `playlist remove-song` | 从歌单移除歌曲（写）→ `{pid,song_ids}` | `--pid`、`--song-ids`、`--confirm`/`--dry-run` |
| `playlist reorder-songs` | 按专辑时间线重排歌单内歌曲（写）→ `{song_ids,tracks}` | `--id`、`--by album`、`--confirm`/`--dry-run` |
| `playlist reorder` | 调整歌单间顺序（写）→ `{order}` | `--order`（逗号分隔歌单 id）、`--confirm`/`--dry-run` |
| `playlist rename` | 改歌单名（写）→ `{id,name}` | `--id`、`--name`、`--confirm`/`--dry-run` |
| `playlist set-desc` | 改歌单描述（写）→ `{id,desc}` | `--id`、`--desc`、`--confirm`/`--dry-run` |
| `playlist set-tags` | 改歌单标签（写）→ `{id,tags}` | `--id`、`--tags`（逗号分隔）、`--confirm`/`--dry-run` |

### account（读）

| 命令 | 说明 |
|------|------|
| `account status` | 登录状态 `{user_id,nickname}`，未登录→`NOT_LOGGED_IN` |
| `account detail` | 账号详情（需登录） |

### like（读 + 写）

| 命令 | 说明 | flag |
|------|------|------|
| `like list` | 红心歌曲 id 列表 → `{song_ids:[...]}`（需登录） | `--uid` |
| `like like` | 喜欢歌曲（写）→ `{id,liked:true}` | `--id`、`--confirm`/`--dry-run` |
| `like unlike` | 取消喜欢歌曲（写）→ `{id,liked:false}` | `--id`、`--confirm`/`--dry-run` |

## JSON 契约示例

```jsonc
// song 精简对象（search / song get / artist 歌曲等通用）
{"id":"347230","name":"海阔天空","artists":[{"id":"11127","name":"Beyond"}],"album":{"id":"34209","name":"海阔天空"},"duration_ms":326000,"fee":"vip"}

// song get --fields url,lyric（合并交付）
{"id":"347230","name":"海阔天空","artists":[...],"album":{...},"duration_ms":326000,"fee":"vip",
 "url":{"id":"347230","url":"http://...","br":128001,"size":5217010,"expire_at":1783510069},
 "lyric":{"lyric":"[00:00.00]海阔天空...","has_translation":false}}

// song get --fields lyric-word
{"lyric-word":{"yrc":"[1000,3000,0]海..."}}

// artist 精简对象
{"id":"11127","name":"Beyond","alias":[],"album_count":146,"mv_count":215}

// album 精简对象（get 含 tracks，new 无 tracks）
{"id":"34209","name":"海阔天空","artist":{"id":"11127","name":"Beyond"},"publish_time":747504000000,"track_count":10,"tracks":[<song 精简对象>...]}

// playlist 精简对象
{"id":"6812423091","name":"我喜欢的音乐","track_count":1823,"creator":{"id":"5052448737","name":"BoboDylan"},"is_own":true}

// playlist tracks
{"tracks":[<song 精简对象>...]}

// account status / detail
{"user_id":"5052448737","nickname":"BoboDylan"}
{"user_id":"5052448737","nickname":"BoboDylan","vip_type":11,"level":9,"playlist_count":51,"follows":7,"followeds":9}

// like list
{"song_ids":["41554554","286720","5279829",...]}

// 写命令（成功，mutating:true）
{"id":"347230","liked":true,"mutating":true}                          // like like
{"id":"347230","liked":false,"mutating":true}                         // like unlike
{"id":"18133251824","name":"夜跑歌单","mutating":true}                  // playlist create
{"deleted_ids":["6812423091"],"mutating":true}                        // playlist delete
{"pid":"6812423091","song_ids":["347230","347231"],"mutating":true}    // playlist add-song
{"song_ids":["67063","66999",...],"tracks":[<song 精简对象>...],"mutating":true}   // playlist reorder-songs
{"order":["111","222","333"],"mutating":true}                          // playlist reorder
{"id":"6812423091","name":"新名字","mutating":true}                     // playlist rename
{"id":"6812423091","desc":"夜跑专用","mutating":true}                   // playlist set-desc
{"id":"6812423091","tags":["跑步","流行"],"mutating":true}              // playlist set-tags

// 写命令预览（--dry-run，mutating:false + dry_run:true，不发请求）
{"id":"347230","liked":true,"mutating":false,"dry_run":true}

// discover toplist
{"id":"19723756","name":"飙升榜","update_frequency":"刚刚更新"}

// search suggest
{"songs":[{"id":"210049","name":"布拉格广场"}],"artists":[...],"albums":[...]}
```

## 运行示例

```bash
./ncm-cli song get --id 347230 --fields detail,url,lyric
./ncm-cli search --keywords 周杰伦 --limit 5
./ncm-cli artist albums --id 11127 --limit 10
./ncm-cli album get --id 34209
./ncm-cli playlist list --uid 5052448737
./ncm-cli discover toplist
./ncm-cli account status

# 直出上游原始 JSON（debug 用）
./ncm-cli --raw song get --id 347230

# 写操作（先预览再执行）
./ncm-cli playlist create --name "夜跑歌单" --dry-run
./ncm-cli playlist create --name "夜跑歌单" --confirm
./ncm-cli playlist add-song --pid 6812423091 --song-ids 347230,347231 --confirm
./ncm-cli like like --id 347230 --confirm

# 歌单整理：先预览重排顺序，再确认写回（reorder-songs 按专辑发布时间+碟号+曲目号还原时间线）
./ncm-cli playlist reorder-songs --id 18133165655 --by album --dry-run
./ncm-cli playlist reorder-songs --id 18133165655 --by album --confirm

# 歌单元数据编辑（先预览再执行）
./ncm-cli playlist rename --id 6812423091 --name "新名字" --confirm
./ncm-cli playlist set-desc --id 6812423091 --desc "夜跑专用" --confirm
./ncm-cli playlist set-tags --id 6812423091 --tags "跑步,流行" --confirm
```
