# release Specification

## Purpose
TBD - created by archiving change release-pipeline. Update Purpose after archive.
## Requirements
### Requirement: tag 触发自动发布

推送形如 `v*` 的 git tag SHALL 触发 GitHub Actions 自动构建并发布 GitHub Release；release SHALL 包含全部平台归档、`checksums.txt` 与 changelog。tag 之外的触发（`workflow_dispatch`）SHALL 仅构建产物（artifact）而不创建 GitHub Release。

#### Scenario: 推送 v* tag 触发发布
- **WHEN** 开发者推送 tag `v0.1.0`
- **THEN** GitHub Actions 触发 release workflow，构建产物并创建 GitHub Release `v0.1.0`，Release 含归档、`checksums.txt` 与 changelog

#### Scenario: 手动触发仅构建不发布
- **WHEN** 通过 `workflow_dispatch` 手动触发且无 tag
- **THEN** workflow 仅构建并上传 artifact，不创建 GitHub Release

### Requirement: 多平台交叉编译矩阵

goreleaser SHALL 交叉编译 5 个 target：`linux/amd64`、`linux/arm64`、`darwin/amd64`、`darwin/arm64`、`windows/amd64`；SHALL NOT 编译 `windows/arm64`。构建 SHALL 禁用 CGO（`CGO_ENABLED=0`）并加 `-trimpath`。

#### Scenario: 5 平台归档产出
- **WHEN** release workflow 执行
- **THEN** 产出恰好 5 个归档：`ncm-cli_<ver>_linux_amd64.tar.gz`、`ncm-cli_<ver>_linux_arm64.tar.gz`、`ncm-cli_<ver>_darwin_amd64.tar.gz`、`ncm-cli_<ver>_darwin_arm64.tar.gz`、`ncm-cli_<ver>_windows_amd64.zip`

#### Scenario: windows arm64 不产出
- **WHEN** release workflow 执行
- **THEN** 产物列表中不存在 `windows_arm64` 归档

### Requirement: 归档格式与校验和

非 windows 平台归档 SHALL 用 `tar.gz`，windows 平台 SHALL 用 `zip`。release SHALL 附带 `checksums.txt`（sha256），覆盖全部归档。

#### Scenario: 平台对应归档格式
- **WHEN** 产物归档
- **THEN** windows 产物为 `.zip`，linux/darwin 产物为 `.tar.gz`

#### Scenario: checksums 覆盖全部归档
- **WHEN** release 完成
- **THEN** `checksums.txt` 含每个归档一行 sha256，行数与归档数一致

### Requirement: changelog 按 Conventional Commits 中文分组

release changelog SHALL 按 commit 前缀分组并使用中文标题：`feat` → 新功能、`fix` → 问题修复、`refactor` → 重构、`docs` → 文档、其余 → 其他；SHALL 排除 `chore:` 前缀 commit。

#### Scenario: commit 归入对应分组
- **WHEN** changelog 生成时 git 历史含 `feat(output): ...`、`fix(client): ...`、`refactor(transform): ...`、`docs: ...`、`chore: ...`
- **THEN** changelog 含「新功能」「问题修复」「重构」「文档」分组，各 commit 归入对应组，`chore:` commit 不出现

### Requirement: 版本信息 ldflags 注入

构建 SHALL 经 ldflags 将 `version`/`commit`/`date` 注入 `ncm-cli/cmd` 包变量（`-X ncm-cli/cmd.version` 等）。tag 发布时 `version` SHALL 为 tag 去掉 `v` 前缀的语义版本（如 tag `v0.1.0` → `0.1.0`）。未注入时变量默认 `dev`/`none`/`unknown`。

#### Scenario: tag 发布版本注入
- **WHEN** 构建 tag `v0.1.0` 的产物
- **THEN** 二进制 `version` 子命令输出含 `"version":"0.1.0"`

#### Scenario: 开发构建占位值
- **WHEN** 未经 ldflags 注入（如 `go run` / `go build` 直建）
- **THEN** `version` 子命令输出 `"version":"dev"`、`"commit":"none"`、`"date":"unknown"`

### Requirement: push/PR 构建测试 CI

push 与 `pull_request` SHALL 触发 CI 执行 `go build ./...` 与 `go test ./...`，为 tag 发布兜底；失败 SHALL 阻断合入。

#### Scenario: push 触发构建测试
- **WHEN** 推送 commit 到任意分支
- **THEN** CI 执行 `go build ./...` 与 `go test ./...`，全绿才通过

