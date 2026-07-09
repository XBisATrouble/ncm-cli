# song-read Specification

## Purpose

定义歌曲资源的只读查询能力，包括歌曲详情、播放地址、LRC 歌词、逐字歌词与相似歌曲。

## Requirements

### Requirement: 歌曲详情查询

`song get` SHALL 支持通过 `--id`（可多值）查询歌曲详情，默认返回精简对象 `{ id, name, artists:[{id,name}], album:{id,name}, duration_ms, fee, alias? }`。

#### Scenario: 查询单曲详情
- **WHEN** Agent 执行 `ncm-cli song get --id 347230`
- **THEN** CLI 返回该歌曲的精简对象，id 为字符串，`fee` 为语义值，时长为 `duration_ms`

#### Scenario: 批量查询
- **WHEN** Agent 传入多个 `--id`
- **THEN** CLI 返回歌曲精简对象数组

#### Scenario: id 不存在
- **WHEN** 传入的 id 在上游无对应歌曲
- **THEN** CLI 返回 `error.code` 为 `NOT_FOUND`

### Requirement: 播放地址查询

`song get --fields url` SHALL 返回歌曲播放地址对象 `{ id, url, br, size, expire_at }`，其中 `expire_at` 为绝对 Unix 秒时间戳。

#### Scenario: 获取播放地址
- **WHEN** Agent 执行 `ncm-cli song get --id 347230 --fields url`
- **THEN** CLI 返回含 `url`、码率 `br`、大小 `size` 及 `expire_at` 的对象

#### Scenario: expire_at 由相对秒换算
- **WHEN** 上游返回相对过期秒数 `expi`
- **THEN** CLI 输出 `expire_at` = 请求时刻 + `expi`，为绝对 Unix 秒时间戳

### Requirement: LRC 歌词查询

`song get --fields lyric` SHALL 返回 `{ lyric, has_translation, translation? }`，`lyric` 为 LRC 文本，存在翻译时 `has_translation` 为 true 并附 `translation`。

#### Scenario: 获取带翻译的歌词
- **WHEN** Agent 执行 `ncm-cli song get --id 347230 --fields lyric`
- **THEN** CLI 返回 LRC 歌词；若上游有 `tlyric`，`has_translation` 为 true 且 `translation` 为翻译 LRC

#### Scenario: 无翻译
- **WHEN** 上游翻译歌词为空
- **THEN** `has_translation` 为 false，不含 `translation` 字段

### Requirement: 逐字歌词查询

`song get --fields lyric-word` SHALL 单独返回逐字歌词 `{ yrc }`，不随默认或 `--fields lyric` 返回。

#### Scenario: 获取逐字歌词
- **WHEN** Agent 执行 `ncm-cli song get --id 185809 --fields lyric-word`
- **THEN** CLI 返回上游 `yrc` 逐字歌词内容

#### Scenario: 逐字歌词不混入 LRC 字段
- **WHEN** Agent 使用 `--fields lyric`（不含 `lyric-word`）
- **THEN** CLI 不返回 `yrc` 字段

### Requirement: 相似歌曲查询

`song similar` SHALL 通过 `--id` 返回相似歌曲列表，每项归一为标准 song 精简对象。

#### Scenario: 查询相似歌曲
- **WHEN** Agent 执行 `ncm-cli song similar --id 347230`
- **THEN** CLI 返回 song 精简对象数组，即使上游使用旧版字段结构（`artists`/`album`/`duration`）也归一为标准 schema
