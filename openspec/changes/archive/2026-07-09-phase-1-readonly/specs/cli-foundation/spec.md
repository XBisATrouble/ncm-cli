## ADDED Requirements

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

CLI SHALL 将所有成功结果包裹为 `{ "data": <payload> }`，所有失败包裹为 `{ "error": { "code": <string>, "message": <string>, "hint"?: <string> } }`。

#### Scenario: 成功输出
- **WHEN** 命令成功
- **THEN** CLI 输出 `{"data": ...}` 到 stdout，并以 exit code 0 退出

#### Scenario: 失败输出
- **WHEN** 命令失败
- **THEN** CLI 输出 `{"error": {"code","message"}}`（`hint` 可选）到 stdout，并以非零 exit code 退出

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
