# account-read Specification

## Purpose

定义账号资源的只读查询能力，包括登录状态与账号详情。

## Requirements

### Requirement: 登录状态查询

`account status` SHALL 返回当前登录状态与基本身份信息 `{ user_id, nickname }`。

#### Scenario: 已登录
- **WHEN** 已登录时执行 `ncm-cli account status`
- **THEN** CLI 返回 `{ user_id, nickname }`，`user_id` 为字符串

#### Scenario: 未登录
- **WHEN** 未登录时执行
- **THEN** CLI 返回 `error.code` 为 `NOT_LOGGED_IN`

### Requirement: 账号详情查询

`account detail` SHALL 返回当前登录账号的详情精简对象 `{ user_id, nickname, vip_type, level, playlist_count, follows, followeds }`。此命令需登录。

#### Scenario: 查询账号详情
- **WHEN** 已登录时执行 `ncm-cli account detail`
- **THEN** CLI 返回账号精简对象，`user_id` 为字符串

#### Scenario: 未登录
- **WHEN** 未登录时执行
- **THEN** CLI 返回 `error.code` 为 `NOT_LOGGED_IN`
