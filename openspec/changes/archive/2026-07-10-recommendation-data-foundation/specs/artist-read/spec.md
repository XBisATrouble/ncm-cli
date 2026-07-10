## ADDED Requirements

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
