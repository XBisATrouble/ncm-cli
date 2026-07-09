## ADDED Requirements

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
