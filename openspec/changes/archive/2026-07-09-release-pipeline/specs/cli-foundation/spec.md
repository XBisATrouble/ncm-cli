## ADDED Requirements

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
