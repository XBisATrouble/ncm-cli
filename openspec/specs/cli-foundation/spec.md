# cli-foundation Specification

## Purpose

定义 ncm-cli 的命令范式、统一输出包裹、机器可读错误码/退出码、通用选项及数据归一约定，作为所有资源命令共享的交付基础。
## Requirements
### Requirement: 命令范式

CLI SHALL 采用 gh 式 `ncm-cli <resource> <action> [flags]` 的资源在前范式，并对每个资源优先提供统一动词 `get` / `list`，资源专属动作才另起名。

#### Scenario: 资源在前的命令结构
- **WHEN** Agent 执行 `ncm-cli song get --id 347230`
- **THEN** CLI 解析出资源 `song`、动作 `get`，并执行对应查询

#### Scenario: 长选项优先，不依赖位置参数
- **WHEN** 命令需要传参
- **THEN** CLI SHALL 仅接受长选项形式（如 `--id`、`--fields`），不通过位置顺序解析参数

#### Scenario: 分层 help
- **WHEN** Agent 执行 `ncm-cli song --help`
- **THEN** CLI 仅披露 `song` 资源下的动作与选项，不列出全部资源

### Requirement: 统一输出包裹

CLI SHALL 将所有成功结果包裹为 `{ "data": <payload> }`，所有失败包裹为 `{ "error": { "code": <string>, "message": <string>, "hint"?: <string> } }`。对有副作用的写命令，成功输出的 `data` 内 SHALL 携带 `"mutating": true` 标记，供 Agent 识别该命令改动了账号数据。

#### Scenario: 成功输出
- **WHEN** 命令成功
- **THEN** CLI 输出 `{"data": ...}` 到 stdout，并以 exit code 0 退出

#### Scenario: 失败输出
- **WHEN** 命令失败
- **THEN** CLI 输出 `{"error": {"code","message"}}`（`hint` 可选）到 stdout，并以非零 exit code 退出

#### Scenario: 写操作副作用标记
- **WHEN** 一条写命令带 `--confirm` 真实执行成功
- **THEN** CLI 输出的 `data` 内含 `"mutating": true`

#### Scenario: 只读命令无副作用标记
- **WHEN** 一条只读命令成功
- **THEN** CLI 输出的 `data` 内不含 `mutating` 字段（等价于无副作用）

### Requirement: 机器可读错误码与退出码

CLI SHALL 使用机器可读字符串 `code` 标识错误类别，并以退出码区分错误类型，供 Agent 编写分支逻辑。

#### Scenario: 未登录
- **WHEN** 需登录的命令在未登录态下调用
- **THEN** `error.code` 为 `NOT_LOGGED_IN`，exit code 为 1，且 `hint` 提示如何处理

#### Scenario: 目标不存在
- **WHEN** 查询的 id 在上游无对应资源
- **THEN** `error.code` 为 `NOT_FOUND`，exit code 为 1

#### Scenario: 参数非法
- **WHEN** 必填 flag 缺失或取值非法（如未知的 `--fields` 值）
- **THEN** `error.code` 为 `INVALID_ARGUMENT`，exit code 为 2

#### Scenario: 上游错误
- **WHEN** 上游返回非 200、网络失败或响应无法解析
- **THEN** `error.code` 为 `UPSTREAM_ERROR`，exit code 为 3

### Requirement: 通用选项 --raw 与 --fields

CLI SHALL 提供全局 `--raw` 选项跳过瘦身直出上游原始 JSON，并在支持字段合并的命令上提供 `--fields` 选项按需拉取附属信息。

#### Scenario: --raw 直出全量
- **WHEN** Agent 在任意读命令加 `--raw`
- **THEN** CLI SHALL 输出上游原始 JSON（仍包裹在 `{"data": ...}` 内），跳过瘦身转换

#### Scenario: --fields 合并交付
- **WHEN** Agent 执行 `ncm-cli song get --id 347230 --fields detail,url,lyric`
- **THEN** CLI 在单次命令内拉取所有指定字段并合并进同一对象返回

### Requirement: id 一律字符串

CLI SHALL 将所有输出中的资源 id 表示为字符串，避免大整数在 JSON number 中的精度丢失。

#### Scenario: 大整数 id 转字符串
- **WHEN** 上游返回形如 `109951166209276274` 的 id
- **THEN** CLI 输出中该 id 为字符串 `"109951166209276274"`

### Requirement: fee 语义化

CLI SHALL 将上游 `fee` 魔数翻译为语义值，不直接暴露原始整数。

#### Scenario: fee 魔数映射
- **WHEN** 上游 `fee` 为 0 / 1 / 4 / 8
- **THEN** CLI 输出对应 `"free"` / `"vip"` / `"paid"` / `"nonmember"`

### Requirement: 时长保留原生毫秒

CLI SHALL 统一以 `duration_ms` 字段输出歌曲时长，保留上游原生毫秒值，不做秒换算。

#### Scenario: 时长字段归一
- **WHEN** 上游返回 `dt` / `duration` / `time` 形式的毫秒时长
- **THEN** CLI 输出统一字段 `duration_ms`，值为原始毫秒整数

### Requirement: 写操作安全模型

所有有副作用的写命令 SHALL 遵循统一的执行门控：默认拒绝执行，须显式 `--confirm` 才真实写入，或以 `--dry-run` 预览而不写入。CLI SHALL NOT 使用交互式 y/n 确认（面向 Agent，无法回车会阻塞）。

#### Scenario: 默认拒绝执行
- **WHEN** 写命令未带 `--confirm` 且未带 `--dry-run`
- **THEN** CLI 返回 `error.code` 为 `INVALID_ARGUMENT`（exit 2），`hint` 提示「写操作需 `--confirm` 或用 `--dry-run` 预览」，且不向上游发送写请求

#### Scenario: --dry-run 预览不写入
- **WHEN** 写命令带 `--dry-run`
- **THEN** CLI 不向上游发送写请求，输出 `{"data": {..., "mutating": false, "dry_run": true}}`，回显将要执行的操作（目标 id、涉及的 song_ids 等），exit 0

#### Scenario: --confirm 真实执行
- **WHEN** 写命令带 `--confirm`
- **THEN** CLI 向上游发送写请求，成功后输出 `{"data": {..., "mutating": true}}`，exit 0

#### Scenario: --dry-run 优先于 --confirm
- **WHEN** 写命令同时带 `--dry-run` 与 `--confirm`
- **THEN** CLI 按 `--dry-run` 处理（预览、不写入）

### Requirement: client 写请求能力

client 层 SHALL 提供 `Post` 以承载上游写端点，并与 `Get` 共享同一套响应处理：HTTP 非 200 映射、上游 `code 301/302 → NOT_LOGGED_IN`、非法 JSON → `UPSTREAM_ERROR`、未配置上游地址 → `INVALID_ARGUMENT`。

#### Scenario: 写请求复用错误映射
- **WHEN** 写请求收到上游 `code` 为 301 或 302
- **THEN** CLI 返回 `error.code` 为 `NOT_LOGGED_IN`（exit 1），与只读命令一致

#### Scenario: 写请求未配置上游
- **WHEN** 未配置上游地址（无 `--upstream` 且无 `NCM_UPSTREAM`）即调用写命令
- **THEN** CLI 返回 `error.code` 为 `INVALID_ARGUMENT`（exit 2），提示配置方式

### Requirement: 上游地址可配置

CLI SHALL NOT 在源码中写死上游 NeteaseCloudMusicApi Enhanced 实例地址；上游地址 SHALL 由调用方通过 `--upstream` flag 或 `NCM_UPSTREAM` 环境变量提供，flag 优先于环境变量。两者都未提供时，CLI SHALL 拒绝发起任何上游请求。

#### Scenario: 通过 flag 配置上游地址
- **WHEN** Agent 执行 `ncm-cli --upstream http://host:3000 song get --id 347230`
- **THEN** CLI 使用 `http://host:3000` 作为上游地址发起请求

#### Scenario: 通过环境变量配置上游地址
- **WHEN** 环境变量 `NCM_UPSTREAM` 设为 `http://host:3000`，Agent 执行 `ncm-cli song get --id 347230`
- **THEN** CLI 使用该环境变量值作为上游地址发起请求

#### Scenario: flag 优先于环境变量
- **WHEN** `NCM_UPSTREAM=http://env:3000` 且 Agent 执行 `ncm-cli --upstream http://flag:3000 song get --id 347230`
- **THEN** CLI 使用 flag 值 `http://flag:3000` 作为上游地址

#### Scenario: 未配置上游地址时拒绝请求
- **WHEN** Agent 在未设置 `--upstream` 且 `NCM_UPSTREAM` 为空时执行任意需上游的命令
- **THEN** CLI 输出 `{"error":{"code":"INVALID_ARGUMENT",...}}`，exit code 为 2，`hint` 提示用 `--upstream` 或 `NCM_UPSTREAM` 配置，且不发起任何网络请求

#### Scenario: 地址尾部斜杠归一
- **WHEN** Agent 传入 `--upstream http://host:3000/`（带尾部斜杠）
- **THEN** CLI SHALL 去掉尾部斜杠后与 path 拼接，避免双斜杠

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

### Requirement: 版本信息自描述

CLI SHALL 经 `version` 子命令与 `--version` flag 输出版本信息，输出 SHALL 遵循统一输出包裹 `{"data":{"version","commit","date"}}`。`version`/`commit`/`date` 变量默认 `dev`/`none`/`unknown`，经构建时 ldflags 注入实际值。`--version` SHALL NOT 输出 cobra 默认的 `ncm-cli version <x>` 纯文本。

#### Scenario: version 子命令输出 JSON
- **WHEN** Agent 执行 `ncm-cli version`
- **THEN** CLI 输出 `{"data":{"version":"<ver>","commit":"<sha>","date":"<rfc3339>"}}` 到 stdout，exit 0

#### Scenario: --version 输出 JSON
- **WHEN** Agent 执行 `ncm-cli --version`
- **THEN** CLI 输出与 `version` 子命令一致的 JSON（非 cobra 默认纯文本），exit 0

#### Scenario: 未注入时占位值
- **WHEN** 二进制未经 ldflags 注入版本（如 `go build` 直建）
- **THEN** `version` 子命令输出 `"version":"dev"`、`"commit":"none"`、`"date":"unknown"`

