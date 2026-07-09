# like-read Specification

## Purpose

定义红心（喜欢）歌曲的只读查询能力，职责单一，仅返回歌曲 id 列表。

## Requirements

### Requirement: 红心歌曲列表

`like list` SHALL 通过 `--uid` 返回该用户红心（喜欢）歌曲的 id 列表 `{ song_ids: [...] }`，职责单一，不返回歌曲详情。

#### Scenario: 查询红心歌曲
- **WHEN** Agent 执行 `ncm-cli like list --uid <your-uid>`
- **THEN** CLI 返回 `{ song_ids: ["41554554","286720",...] }`，每个 id 为字符串

#### Scenario: 需详情时自行组合
- **WHEN** Agent 需要红心歌曲的详情
- **THEN** Agent 使用 `like list` 拿到 `song_ids` 后自行调用 `song get --id ...` 批量拉取（`like list` 本身不返回详情）

#### Scenario: 未登录
- **WHEN** 未登录时调用
- **THEN** CLI 返回 `error.code` 为 `NOT_LOGGED_IN`
