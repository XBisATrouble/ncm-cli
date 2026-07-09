## ADDED Requirements

### Requirement: 分页元信息输出

支持 `--limit` / `--offset` 的 list 类命令（`search`、`playlist list`、`playlist tracks`）SHALL 在 `data` 内输出 `page` 子对象，承载分页上下文，使 Agent 可自驱动翻页而无需猜测。`page` SHALL 包含字段 `limit`（请求每页数量）、`offset`（请求偏移）、`total`（总条数，可空）、`has_more`（是否还有下一页）、`next_offset`（下一页偏移）。

字段语义与推导规则：

- `limit` / `offset`：取自命令实际生效的 `--limit` / `--offset`（默认 30 / 0）。
- `total`：当上游端点提供总数时填充（`search` 取 `result.songCount`）；端点不提供时 SHALL 为 `null`（`playlist list` / `playlist tracks`），且 SHALL NOT 为补全 `total` 发起额外上游请求。
- `has_more`：按端点取最可靠的上游信号推导——`search` 为 `offset + returned < total`；`playlist tracks` 为 `returned == limit`（`returned` 为本次实际返回条数）；`playlist list` 为上游顶层 `more` 布尔。上游信号缺失时回退：`search` / `playlist tracks` 回退 `returned == limit`（真分页）；`playlist list` 的 `more` 缺失回退 `false`（该端点为 limit+1 模式，`returned==limit` 恒真不可用，design D3），均不报错。
- `next_offset`：统一为 `offset + returned`，与 `total` 有无无关。
- `returned` 不作为 `page` 字段输出（Agent 可从 `data` 内业务数组长度获知）。

`--raw` 模式 SHALL 直出上游原始 JSON（已含 `songCount` / `more` 等字段），不包裹 `page` 子对象。单资源命令（`song get` / `album get` / `playlist get` 等）SHALL NOT 输出 `page`。

#### Scenario: 分页命令输出 page 子对象
- **WHEN** Agent 执行 `ncm-cli search --keywords 周杰伦 --limit 10 --offset 0`，上游 `result.songCount` 为 271 且返回 10 首
- **THEN** CLI 输出 `{"data":{"songs":[...],"page":{"limit":10,"offset":0,"total":271,"has_more":true,"next_offset":10}}}`

#### Scenario: total 无来源时为 null
- **WHEN** Agent 执行 `ncm-cli playlist tracks --id <id> --limit 30 --offset 0` 返回 30 首
- **THEN** CLI 输出的 `page.total` 为 `null`，`page.has_more` 为 `true`（`returned==limit`），`page.next_offset` 为 30

#### Scenario: 末页 has_more 为 false
- **WHEN** Agent 执行 `ncm-cli playlist tracks --id <id> --limit 30 --offset 180`，歌单共 200 首且本页返回 20 首
- **THEN** CLI 输出的 `page.has_more` 为 `false`（`returned < limit`），`page.next_offset` 为 200，`page.total` 为 `null`

#### Scenario: 上游 more 字段驱动 has_more
- **WHEN** Agent 执行 `ncm-cli playlist list --uid <uid> --limit 30 --offset 0`，上游顶层 `more` 为 `true`
- **THEN** CLI 输出的 `page.has_more` 为 `true`，`page.total` 为 `null`（端点无总数）

#### Scenario: --raw 不包裹 page
- **WHEN** Agent 在分页命令上加 `--raw`
- **THEN** CLI 直出上游原始 JSON（包裹在 `{"data":...}` 内），不含 CLI 构造的 `page` 子对象

#### Scenario: 单资源命令无 page
- **WHEN** Agent 执行 `ncm-cli song get --id 347230`
- **THEN** CLI 输出的 `data` 为纯业务对象，不含 `page` 字段

#### Scenario: 上游分页信号缺失时降级
- **WHEN** 上游 `songCount`（search）/ `more`（playlist list）字段意外缺失
- **THEN** CLI 不报错：`search` 的 `total` 为 `null`、`has_more` 回退 `returned == limit`；`playlist list` 的 `has_more` 回退 `false`（limit+1 模式 `returned==limit` 恒真不可用）
