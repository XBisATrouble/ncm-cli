## Why

ncm-cli 的最终产物是单一二进制，但目前完全没有自动化构建链路：从未打过 tag、`main.go` 无版本注入点、无 CI/CD。需要一个「推送 tag → 自动交叉编译多平台二进制 → 发布 GitHub Release（含 changelog 与 checksums）」的链路，让下游 Agent 能取到带版本号的稳定产物，并据版本号自检输出契约兼容性。同时补充 push/PR 的构建测试 CI，给 tag 发布兜底，避免 tag 推上去才发现编译失败。

## What Changes

**版本注入与 `version` 命令（cmd 层，纯本地元命令，不触达 client/transform）**

- `cmd` 包新增 `version` / `commit` / `date` 三个变量（默认 `dev` / `none` / `unknown`），由 goreleaser 经 ldflags `-X ncm-cli/cmd.version=...` 等注入，构建时定型
- 新增 `ncm-cli version` 子命令，输出 `{"data":{"version","commit","date"}}`，遵循统一输出包裹（非 gh 式资源动作，属 CLI 自描述元命令）
- 新增 `--version` flag，经 cobra `SetVersionTemplate` 自定义为 JSON 输出，与 `version` 子命令一致；**不复用** cobra 默认的 `ncm-cli version 0.1.0` 纯文本（违反 JSON 契约）

**发布链路（新 capability `release`）**

- 引入 goreleaser v2，新增 `.goreleaser.yaml`：`CGO_ENABLED=0` + `-trimpath`、5 格平台矩阵（`linux`/`darwin` × `amd64`/`arm64` + `windows/amd64`，windows arm64 排除）、ldflags 注入、`tar.gz`/`zip` 归档、`checksums.txt`、中文 Conventional Commits changelog 分组
- 新增 `.github/workflows/release.yml`：`push tags v*` 触发 + `workflow_dispatch` 手动，调 `goreleaser-action@v6` 发布 GitHub Release
- 新增 `.github/workflows/ci.yml`：push/PR 触发 `go build ./... && go test ./...`，给 tag 发布兜底

## Capabilities

### New Capabilities

- `release`: goreleaser 驱动的发布链路——tag 触发、多平台交叉编译、归档与校验和生成、GitHub Release 发布与按 Conventional Commits 分组的中文 changelog

### Modified Capabilities

- `cli-foundation`: 新增「版本信息注入」Requirement——`version`/`commit`/`date` 变量经 ldflags 注入、`version` 子命令与 `--version` flag 的 JSON 输出契约

## Impact

- **代码模块**：`cmd`（新增 `cmd/version.go`，`cmd/root.go` 注册 `version` 子命令与 `--version` JSON 模板）；`main.go` 不动；**不涉及** `client` / `transform`（`version` 为纯本地元命令，不发 HTTP）
- **配置文件（均新增）**：`.goreleaser.yaml`、`.github/workflows/release.yml`、`.github/workflows/ci.yml`
- **spec**：新增 `release`；扩展 `cli-foundation`
- **依赖**：Go module 依赖不变（cobra 不变）；新增 goreleaser v2 作为**构建时工具**（非运行期依赖，不入 `go.mod`，CI 经 `goreleaser-action` 自动安装）
