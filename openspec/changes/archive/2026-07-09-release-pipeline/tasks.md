## 1. 版本注入点与 version 命令（cmd 层，纯本地元命令，不涉 client/transform）

- [x] 1.1 实现 `cmd/version.go`：声明 `version`/`commit`/`date` 变量（默认 `dev`/`none`/`unknown`）与 `Version()` 函数，输出 `{"data":{"version","commit","date"}}` JSON
- [x] 1.2 在 `cmd/root.go` 注册 `version` 子命令，并设 `rootCmd.Version` + `SetVersionTemplate` 使 `--version` 输出同款 JSON（非 cobra 默认纯文本）
- [x] 1.3 补 `cmd/version_test.go`：验证 `version` 子命令与 `--version` flag 输出 JSON 契约，未注入时为 `dev`/`none`/`unknown`

## 2. goreleaser 配置与本地验证

- [x] 2.1 实现 `.goreleaser.yaml`：5 格矩阵（`windows/arm64` 经 `ignore` 排除）、`CGO_ENABLED=0` + `-trimpath`、ldflags 注入 `ncm-cli/cmd` 包、`tar.gz`/`zip` 归档（`format_overrides`）、`checksums.txt`、中文 changelog 分组 + 排除 `^chore:`
- [x] 2.2 本地 `goreleaser check` 通过，`goreleaser release --snapshot --clean` 产出 5 归档 + `checksums.txt`，解压后 `version` 子命令输出含注入版本值

## 3. GitHub Actions workflows

- [x] 3.1 实现 `.github/workflows/release.yml`：`on.push.tags v*` + `workflow_dispatch`，`permissions: contents: write`，`goreleaser-action@v6`（`distribution: goreleaser`，`version: "~> v2"`），`env: GITHUB_TOKEN`
- [x] 3.2 实现 `.github/workflows/ci.yml`：`on: [push, pull_request]`，执行 `go build ./...` 与 `go test ./...`

## 4. 文档更新

- [x] 4.1 更新 `README.md`：快速开始补 `ncm-cli version` 示例，新增「发布流程」小节说明 tag 触发 release 与 CI 兜底
