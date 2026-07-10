# artist-read Specification

## Purpose

定义歌手资源的只读查询能力，包括歌手详情、热门歌曲、全部歌曲与专辑列表。
## Requirements
### Requirement: 歌手详情查询

`artist get` SHALL 通过 `--id` 返回歌手精简对象 `{ id, name, alias, album_count, mv_count }`。

#### Scenario: 查询歌手详情
- **WHEN** Agent 执行 `ncm-cli artist get --id 11127`
- **THEN** CLI 返回歌手精简对象，`album_count` 映射自上游 `albumSize`，`mv_count` 映射自 `mvSize`

#### Scenario: id 不存在
- **WHEN** 传入的歌手 id 无对应资源
- **THEN** CLI 返回 `error.code` 为 `NOT_FOUND`

### Requirement: 歌手热门歌曲

`artist hot-songs` SHALL 通过 `--id` 返回该歌手的热门歌曲（Top 50），每项为 song 精简对象。

#### Scenario: 查询热门歌曲
- **WHEN** Agent 执行 `ncm-cli artist hot-songs --id 11127`
- **THEN** CLI 返回 song 精简对象数组

### Requirement: 歌手全部歌曲

`artist all-songs` SHALL 通过 `--id` 返回歌手全部歌曲，支持 `--limit` / `--offset` 分页。

#### Scenario: 分页查询全部歌曲
- **WHEN** Agent 执行 `ncm-cli artist all-songs --id 11127 --limit 20 --offset 0`
- **THEN** CLI 返回对应页的 song 精简对象数组

### Requirement: 歌手专辑列表

`artist albums` SHALL 通过 `--id` 返回歌手专辑列表，支持 `--limit` / `--offset` 分页，每项为专辑精简对象。

#### Scenario: 查询歌手专辑
- **WHEN** Agent 执行 `ncm-cli artist albums --id 11127 --limit 10`
- **THEN** CLI 返回专辑精简对象数组，每项带专辑 id 与名称

### Requirement: 相似歌手查询

`artist similar` SHALL 通过 `--id` 返回与指定歌手相似的歌手列表，每项为歌手精简对象，用于从收藏/高频歌手扩展艺术家谱系。此命令需登录。

上游 `/simi/artist?id=` 返回 `artists[]` 为旧版歌手结构，含 `alg` 算法标记；transform 须瘦身冗余字段（img1v1/picId 等），id 转字符串。

#### Scenario: 获取相似歌手
- **WHEN** 已登录 Agent 执行 `ncm-cli artist similar --id 12258`
- **THEN** CLI 返回歌手精简对象数组，每项含 `id`（字符串）、`name`、`music_size`、`album_size`

#### Scenario: 缺少 id
- **WHEN** `--id` 缺失
- **THEN** CLI 返回 `error.code` 为 `INVALID_ARGUMENT`（exit 2）

#### Scenario: 未登录
- **WHEN** 未登录时调用
- **THEN** CLI 返回 `error.code` 为 `NOT_LOGGED_IN`

