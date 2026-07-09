# album-read Specification

## Purpose

定义专辑资源的只读查询能力，包括专辑详情与新碟上架。

## Requirements

### Requirement: 专辑详情查询

`album get` SHALL 通过 `--id` 返回专辑精简对象 `{ id, name, artist:{id,name}, publish_time, track_count, tracks }`，其中 `tracks` 为该专辑曲目的 song 精简对象数组。

#### Scenario: 查询专辑详情
- **WHEN** Agent 执行 `ncm-cli album get --id 34209`
- **THEN** CLI 返回专辑精简对象，含专辑基本信息与曲目列表 `tracks`

#### Scenario: id 不存在
- **WHEN** 传入的专辑 id 无对应资源
- **THEN** CLI 返回 `error.code` 为 `NOT_FOUND`

### Requirement: 新碟上架

`album new` SHALL 返回新上架专辑列表，支持 `--limit` / `--offset` 分页，每项为专辑精简对象。

#### Scenario: 查询新碟上架
- **WHEN** Agent 执行 `ncm-cli album new --limit 20`
- **THEN** CLI 返回专辑精简对象数组，每项含 `id`、`name`、`artist`、`publish_time`
