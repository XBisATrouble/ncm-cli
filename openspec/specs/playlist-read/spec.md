# playlist-read Specification

## Purpose

定义歌单资源的只读查询能力，包括用户歌单列表、歌单详情与歌单全部歌曲。

## Requirements

### Requirement: 用户歌单列表

`playlist list` SHALL 通过 `--uid` 返回该用户的歌单列表，每项为歌单精简对象 `{ id, name, track_count, creator:{id,name}, is_own }`，支持 `--limit` / `--offset` 分页。

#### Scenario: 查询用户歌单
- **WHEN** Agent 执行 `ncm-cli playlist list --uid <your-uid>`
- **THEN** CLI 返回歌单精简对象数组

#### Scenario: is_own 归属标记
- **WHEN** 歌单创建者为当前登录用户（或为红心歌单 `specialType==5`）
- **THEN** 该歌单 `is_own` 为 true，否则为 false（收藏的他人歌单）

### Requirement: 歌单详情查询

`playlist get` SHALL 通过 `--id` 返回歌单精简对象 `{ id, name, track_count, creator:{id,name}, is_own }`。

#### Scenario: 查询歌单详情
- **WHEN** Agent 执行 `ncm-cli playlist get --id 6812423091`
- **THEN** CLI 返回歌单精简对象

#### Scenario: id 不存在
- **WHEN** 传入的歌单 id 无对应资源
- **THEN** CLI 返回 `error.code` 为 `NOT_FOUND`

### Requirement: 歌单全部歌曲

`playlist tracks` SHALL 通过 `--id` 返回歌单内全部歌曲，支持 `--limit` / `--offset` 分页，每项为 song 精简对象（复用 song schema）。

#### Scenario: 查询歌单歌曲
- **WHEN** Agent 执行 `ncm-cli playlist tracks --id 6812423091 --limit 50`
- **THEN** CLI 返回 `{ tracks: [song 精简对象...] }`
