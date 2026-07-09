# discover-read Specification

## Purpose

定义发现/推荐类只读能力，包括每日推荐歌曲、每日推荐歌单、私人 FM、推荐新音乐与榜单列表。

## Requirements

### Requirement: 每日推荐歌曲

`discover daily-songs` SHALL 返回当前登录用户的每日推荐歌曲，每项为 song 精简对象。此命令需登录。

#### Scenario: 获取每日推荐歌曲
- **WHEN** 已登录 Agent 执行 `ncm-cli discover daily-songs`
- **THEN** CLI 返回 song 精简对象数组

#### Scenario: 未登录
- **WHEN** 未登录时调用
- **THEN** CLI 返回 `error.code` 为 `NOT_LOGGED_IN`

### Requirement: 每日推荐歌单

`discover daily-playlists` SHALL 返回当前登录用户的每日推荐歌单，每项为歌单精简对象。此命令需登录。

#### Scenario: 获取每日推荐歌单
- **WHEN** 已登录 Agent 执行 `ncm-cli discover daily-playlists`
- **THEN** CLI 返回歌单精简对象数组，每项含 `id`、`name`、`track_count`

### Requirement: 私人 FM

`discover fm` SHALL 返回私人 FM 推送的歌曲，每项为 song 精简对象。此命令需登录。

#### Scenario: 获取私人 FM
- **WHEN** 已登录 Agent 执行 `ncm-cli discover fm`
- **THEN** CLI 返回 song 精简对象数组

### Requirement: 推荐新音乐

`discover new-songs` SHALL 返回推荐新音乐列表，支持 `--limit`，每项为 song 精简对象。

#### Scenario: 获取推荐新音乐
- **WHEN** Agent 执行 `ncm-cli discover new-songs --limit 10`
- **THEN** CLI 返回 song 精简对象数组（从上游 `result[].song` 归一）

### Requirement: 榜单列表

`discover toplist` SHALL 返回全部榜单，每项含榜单 id、名称与更新频率。

#### Scenario: 获取榜单列表
- **WHEN** Agent 执行 `ncm-cli discover toplist`
- **THEN** CLI 返回榜单数组，每项 `{ id, name, update_frequency }`，id 为字符串
