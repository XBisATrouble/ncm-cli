# search Specification

## Purpose

定义搜索能力，包括综合搜索与搜索建议。

## Requirements

### Requirement: 综合搜索

`search` SHALL 通过 `--keywords` 执行综合搜索，返回 `{ "songs":[song 精简对象...], "page":{...} }` 形式的对象，支持 `--limit` / `--offset` 分页；`page.total` 取上游 `result.songCount`，`page.has_more` 为 `offset + returned < total`，`page.next_offset` 为 `offset + returned`。每项 song 精简对象带可串联下一步命令的 id。`page` 子对象契约见 `cli-foundation`「分页元信息输出」。

#### Scenario: 搜索歌曲
- **WHEN** Agent 执行 `ncm-cli search --keywords 周杰伦 --limit 10`
- **THEN** CLI 返回 `{"data":{"songs":[song 精简对象...],"page":{...}}}`，每项带 id，`page.total` 为上游 `songCount`

#### Scenario: 分页
- **WHEN** Agent 传入 `--limit` 与 `--offset`
- **THEN** CLI 将分页参数透传上游并返回对应页结果，`page.offset`/`page.next_offset` 反映当前页与下一页偏移

#### Scenario: 无结果
- **WHEN** 关键词无匹配
- **THEN** CLI 返回 `{"data":{"songs":[],"page":{"limit":...,"offset":...,"total":0,"has_more":false,"next_offset":...}}}`，exit code 0

### Requirement: 搜索建议

`search suggest` SHALL 通过 `--keywords` 返回搜索建议，包含歌曲、歌手、专辑三类，每项带对应 id 与名称。

#### Scenario: 获取搜索建议
- **WHEN** Agent 执行 `ncm-cli search suggest --keywords 周杰伦`
- **THEN** CLI 返回 `{ songs:[{id,name}], artists:[{id,name}], albums:[{id,name}] }` 形式的建议，id 为字符串
