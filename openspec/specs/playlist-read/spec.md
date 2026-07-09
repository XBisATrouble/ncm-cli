# playlist-read Specification

## Purpose

定义歌单资源的只读查询能力，包括用户歌单列表、歌单详情与歌单全部歌曲。

## Requirements

### Requirement: 用户歌单列表

`playlist list` SHALL 通过 `--uid` 返回 `{ "playlists":[歌单精简对象...], "page":{...} }` 形式的对象，每项为歌单精简对象 `{ id, name, track_count, creator:{id,name}, is_own }`，支持 `--limit` / `--offset` 分页。`page.total` 为 `null`（端点无总数），`page.has_more` 取上游顶层 `more` 布尔，`page.next_offset` 为 `offset + returned`。`page` 子对象契约见 `cli-foundation`「分页元信息输出」。

#### Scenario: 查询用户歌单
- **WHEN** Agent 执行 `ncm-cli playlist list --uid <your-uid>`
- **THEN** CLI 返回 `{"data":{"playlists":[歌单精简对象...],"page":{...}}}`，`page.has_more` 反映上游 `more`

#### Scenario: is_own 归属标记
- **WHEN** 歌单创建者为当前登录用户（或为红心歌单 `specialType==5`）
- **THEN** 该歌单 `is_own` 为 true，否则为 false（收藏的他人歌单）

#### Scenario: limit+1 返回模式
- **WHEN** 上游对 `/user/playlist` 返回条数为 `limit + 1`（多返一条用于判断 `more`）
- **THEN** CLI `page.limit` 为请求值，`page` 如实反映实际返回条数，`page.has_more` 取上游 `more` 而非由 `returned` 推断

### Requirement: 歌单详情查询

`playlist get` SHALL 通过 `--id` 返回歌单精简对象 `{ id, name, track_count, creator:{id,name}, is_own }`。

#### Scenario: 查询歌单详情
- **WHEN** Agent 执行 `ncm-cli playlist get --id 6812423091`
- **THEN** CLI 返回歌单精简对象

#### Scenario: id 不存在
- **WHEN** 传入的歌单 id 无对应资源
- **THEN** CLI 返回 `error.code` 为 `NOT_FOUND`

### Requirement: 歌单全部歌曲

`playlist tracks` SHALL 通过 `--id` 返回 `{ "tracks":[song 精简对象...], "page":{...} }` 形式的对象，支持 `--limit` / `--offset` 分页，每项为 song 精简对象（复用 song schema）。`page.total` 为 `null`（`/playlist/track/all` 端点无 total 字段，总数归 `playlist get` 的 `track_count`），`page.has_more` 为 `returned == limit`，`page.next_offset` 为 `offset + returned`。`page` 子对象契约见 `cli-foundation`「分页元信息输出」。

#### Scenario: 查询歌单歌曲
- **WHEN** Agent 执行 `ncm-cli playlist tracks --id 6812423091 --limit 50`
- **THEN** CLI 返回 `{"data":{"tracks":[song 精简对象...],"page":{"limit":50,"offset":0,"total":null,"has_more":...,"next_offset":50}}}`

#### Scenario: 末页判定
- **WHEN** 本页返回条数小于 `--limit`
- **THEN** CLI 输出的 `page.has_more` 为 `false`，`page.next_offset` 为 `offset + returned`

#### Scenario: 越界翻页返回空
- **WHEN** Agent 传入的 `--offset` 超过歌单歌曲总数
- **THEN** CLI 返回 `{"data":{"tracks":[],"page":{"limit":...,"offset":...,"total":null,"has_more":false,"next_offset":...}}}`，exit code 0
