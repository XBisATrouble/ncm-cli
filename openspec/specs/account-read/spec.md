# account-read Specification

## Purpose

定义账号资源的只读查询能力，包括登录状态与账号详情。
## Requirements
### Requirement: 登录状态查询

`account status` SHALL 返回当前登录状态与基本身份信息 `{ user_id, nickname }`。

#### Scenario: 已登录
- **WHEN** 已登录时执行 `ncm-cli account status`
- **THEN** CLI 返回 `{ user_id, nickname }`，`user_id` 为字符串

#### Scenario: 未登录
- **WHEN** 未登录时执行
- **THEN** CLI 返回 `error.code` 为 `NOT_LOGGED_IN`

### Requirement: 账号详情查询

`account detail` SHALL 返回当前登录账号的详情精简对象 `{ user_id, nickname, vip_type, level, playlist_count, follows, followeds }`。此命令需登录。

#### Scenario: 查询账号详情
- **WHEN** 已登录时执行 `ncm-cli account detail`
- **THEN** CLI 返回账号精简对象，`user_id` 为字符串

#### Scenario: 未登录
- **WHEN** 未登录时执行
- **THEN** CLI 返回 `error.code` 为 `NOT_LOGGED_IN`

### Requirement: 最近播放查询

`account recent` SHALL 返回上游登录账号的最近播放歌曲时间线，每项为 song 精简对象并附播放时刻 `played_at`。支持 `--limit`。此命令需登录，服务上游登录账号自身数据。

上游 `/record/recent/song` 的歌曲对象位于 `item.data`（非 `item.song`），外层 `playTime` 为绝对毫秒时间戳；`data` 外层有 `list`/`total` 包裹。歌曲为新版结构（`ar`/`al`/`dt`/`alia`）。

#### Scenario: 获取最近播放
- **WHEN** 已登录 Agent 执行 `ncm-cli account recent --limit 20`
- **THEN** CLI 返回 song 精简对象数组，每项含 `id`（字符串）、`name`、`artists`、`album`、`duration_ms`、`played_at`

#### Scenario: 未登录
- **WHEN** 未登录时调用
- **THEN** CLI 返回 `error.code` 为 `NOT_LOGGED_IN`

### Requirement: 播放排行查询

`account record` SHALL 返回上游登录账号的听歌排行，每项含播放次数与热度分及 song 精简对象。`--type week|all` 分别映射上游 `type=1`（周榜）/`type=0`（总榜），默认 `week`。此命令需登录。

上游 `/user/record` 顶层直接返回 `weekData`/`allData`（无 `data` 包裹），每项为 `{playCount, score, song}`，`song` 为新版结构。

#### Scenario: 获取周播放排行
- **WHEN** 已登录 Agent 执行 `ncm-cli account record --type week`
- **THEN** CLI 返回数组，每项 `{ play_count, score, song }`，`song` 为精简对象，其 `id` 为字符串

#### Scenario: 获取总播放排行
- **WHEN** Agent 执行 `ncm-cli account record --type all`
- **THEN** CLI 从上游 `allData` 归一返回同结构数组

#### Scenario: 未登录
- **WHEN** 未登录时调用
- **THEN** CLI 返回 `error.code` 为 `NOT_LOGGED_IN`

### Requirement: 收藏专辑查询

`account albums` SHALL 返回上游登录账号收藏的专辑列表，支持 `--limit`/`--offset`，每项为专辑精简对象。此命令需登录。

上游 `/album/sublist` 响应含 `count`/`hasMore`/`data[]`，每项 `{id,name,artists,size,subTime}`，其中 `artists` 为冗余旧版歌手对象，transform 须瘦身。

#### Scenario: 获取收藏专辑
- **WHEN** 已登录 Agent 执行 `ncm-cli account albums --limit 30`
- **THEN** CLI 返回专辑精简对象数组，每项含 `id`（字符串）、`name`、`artists`、`track_count`、`sub_time`，并附分页元信息

#### Scenario: 未登录
- **WHEN** 未登录时调用
- **THEN** CLI 返回 `error.code` 为 `NOT_LOGGED_IN`

### Requirement: 收藏歌手查询

`account artists` SHALL 返回上游登录账号收藏的歌手列表，支持 `--limit`/`--offset`，每项为歌手精简对象。此命令需登录。

上游 `/artist/sublist` 响应含 `count`/`hasMore`/`data[]`；歌手对象为旧版结构（含 img1v1/picId 等冗余），transform 须瘦身。

#### Scenario: 获取收藏歌手
- **WHEN** 已登录 Agent 执行 `ncm-cli account artists --limit 30`
- **THEN** CLI 返回歌手精简对象数组，每项含 `id`（字符串）、`name`、`music_size`、`album_size`，并附分页元信息

#### Scenario: 无收藏歌手
- **WHEN** 账号未收藏任何歌手（上游 `count=0`）
- **THEN** CLI 返回空数组，不报错

#### Scenario: 未登录
- **WHEN** 未登录时调用
- **THEN** CLI 返回 `error.code` 为 `NOT_LOGGED_IN`

