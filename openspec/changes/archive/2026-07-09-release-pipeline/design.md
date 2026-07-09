## Context

ncm-cli 是面向 Agent 的 Go CLI，最终产物为单一二进制。当前状态：Go 1.24.13、唯一依赖 cobra、commit 全为中文 Conventional Commits（`feat`/`fix`/`refactor`/`docs`/`chore`），但**无 CI/CD、从未打过 tag、`main.go` 无版本注入点**。本 change 引入 goreleaser 驱动的「tag → 多平台二进制 → GitHub Release」链路，并补齐版本注入点与 `version` 自描述命令。

关键约束：
- 面向 Agent：所有输出统一 JSON 契约，`version` / `--version` 也不例外。
- 上游网易云无官方文档，端点行为靠实测——本 change 不触达上游端点，但 goreleaser 行为同样靠**本地干跑实测**确认（不照抄网络老示例）。

## Goals / Non-Goals

**Goals:**
- 推送 `v*` tag 自动交叉编译 5 平台二进制并发布 GitHub Release（含 `checksums.txt` + 中文分组 changelog）
- 版本号 `ldflags` 注入二进制，`version` 子命令与 `--version` flag 输出统一 JSON
- 补 push/PR 的 `go build` + `go test` CI 给 tag 发布兜底

**Non-Goals:**
- 不做包管理器分发（brew / scoop / deb / rpm）——nFPM 留待后续 change
- 不做代码签名（cosign / gpg）
- 不做 Docker 镜像（CLI 无需容器分发）
- 不做 nightly / prerelease 自动通道

## Decisions

### D1: goreleaser v2 vs 纯 GitHub Actions（选 goreleaser）

**选 goreleaser v2**。被否替代：纯 GHA 手写 matrix + `softprops/action-gh-release`。

否决理由：
- changelog 自动按 Conventional Commits 分组（`feat`→新功能 / `fix`→问题修复…）；纯 GHA 用 GitHub 原生 `generate_release_notes` 只能列流水账，中文 commit 可读性差。
- 归档 / checksums / 版本注入 / 矩阵一份 `.goreleaser.yaml` 声明式搞定；纯 GHA 散在多步 yaml。
- 与项目「契约即文档」风格一致（`.goreleaser.yaml` 即声明式契约）。
- 代价是多一个构建时工具，但 CI 经 `goreleaser-action` 自动安装，无需入 `go.mod`。

**实测支撑**：本地 `goreleaser release --snapshot --clean` + `--skip=publish` 真发布干跑均通过——5 target 构建、zip 自动切换、`checksums.txt`、中文 changelog 分组、ldflags 注入全部验证生效。

### D2: 版本注入点放 `cmd` 包（非 `main` 包）

**选 `cmd` 包**：`cmd/version.go` 声明 `version`/`commit`/`date` 变量，ldflags `-X ncm-cli/cmd.version=...`。被否替代：放 `main` 包（goreleaser 默认 `-X main.version`，免配置）。

否决理由：cobra 项目惯例将版本逻辑（`rootCmd.Version`、`version` 子命令）内聚在 `cmd` 包，`main.go` 只留 `cmd.Execute()`。多一行 ldflags 配置换取内聚，值得。

**实测支撑**：注入后二进制输出 `{"data":{"version":"0.1.0","commit":"af1dc1a","date":"2026-07-09T..."}}`，对比 `go run .` 为 `dev`/`none`/`unknown`，注入生效。

### D3: `--version` 走 `SetVersionTemplate`（方案 2）

**选** cobra `rootCmd.Version` + `SetVersionTemplate` 自定义 JSON。被否替代：不设 `rootCmd.Version`，只做 `version` 子命令（方案 1）。

否决理由：面向 Agent，`--version` 也应输出 JSON（Agent 可能 `ncm-cli --version` 自检契约版本）。方案 1 下 `--version` 不存在，Agent 误用会拿到 cobra 默认纯文本或报错，破坏 JSON 契约一致性。

### D4: 平台矩阵 5 格（windows arm64 排除）

**选** `linux`/`darwin` × `amd64`/`arm64` + `windows/amd64`。被否替代：
- A. 含 `windows/arm64`（6 格）：Agent 跑 Windows ARM 概率极低，多一产物噪音。
- B. 仅 4 格无 windows：上游网易云生态有 Windows 用户，`amd64` 必备。

**实测支撑**：`ignore` 配置生效，`windows_amd64.zip` 自动切 zip，其余 `.tar.gz`。

### D5: changelog 中文分组 + `chore` 排除

groups: 新功能（`^feat`）/ 问题修复（`^fix`）/ 重构（`^refactor`）/ 文档（`^docs`）/ 其他；`filters.exclude: ^chore:`。

**实测支撑**：7 条中文 commit 正确归入 4 组，`chore: 更新依赖` 被排除。

### D6: 两个 goreleaser v2 配置坑（实测踩到）

1. `snapshot.name_template` 已废弃 → 删除该节。
2. `archives.format` → `archives.formats`（复数）；`format_overrides` 内也用 `formats`。

被否替代：照抄网络/训练数据老示例。否决：会在 CI 冒 deprecation 警告甚至失败。这是 CLAUDE.md「新接触先实测、不猜」的直接价值——网上老示例普遍带这两项废弃字段。

### D7: GHA workflow 设计

`release.yml`：`on.push.tags v*` + `workflow_dispatch`；`permissions: contents: write`；`goreleaser-action@v6`（`distribution: goreleaser`，`version: "~> v2"`）；`env: GITHUB_TOKEN`。
`ci.yml`：`on: [push, pull_request]`；`go build ./... && go test ./...`。

tag → release 时序：

```mermaid
sequenceDiagram
    participant Dev as 开发者
    participant Git as Git Repo
    participant GHA as GitHub Actions
    participant GR as goreleaser
    participant GH as GitHub Release
    Dev->>Git: git tag v0.1.0 && git push origin v0.1.0
    Git->>GHA: 触发 workflow (on.push.tags v*)
    GHA->>GHA: checkout + setup-go 1.24.13
    GHA->>GR: goreleaser-action@v6
    GR->>GR: build 5 target + archives + checksums + changelog
    GR->>GH: 创建 Release，上传产物 + checksums + changelog
    GH-->>Dev: Release URL
```

> 本地干跑覆盖了 goreleaser 本体，**未覆盖** GHA 那层（`goreleaser-action`）。这层靠 context7 文档 + 参考项目 `release.yml` 成熟写法兜底，首个 tag 推送时自然验证。

## Risks / Trade-offs

- [goreleaser-action 与 goreleaser v2 版本漂移] → 锁定 `version: "~> v2"`，CI 失败可快速定位。
- [首个 tag 推送才发现 GHA 层问题] → `ci.yml` 先行 `build+test` 兜底；首个 tag 可用 `workflow_dispatch` 手动触发先观察。
- [changelog 依赖 commit 规范] → 已有中文 Conventional Commits 约定；不规范 commit 落「其他」组（可接受）。
- [本地无 goreleaser 无法干跑] → `brew install goreleaser`；`goreleaser check` 可离线校验配置语法。

## Migration Plan

1. `apply` 实现 `cmd/version.go` + `cmd/root.go` 注册 `version` 子命令与 `--version` 模板。
2. 加 `.goreleaser.yaml` + `.github/workflows/{release,ci}.yml`。
3. 本地 `goreleaser release --snapshot --clean` 验证（无需 tag、不推远端）。
4. 推首个 tag（倾向 `v0.1.0`）触发真实 release；可先用 `workflow_dispatch` 手动观察。

**回滚**：删除 `.github/` 与 `.goreleaser.yaml`；`version` 变量回退不影响功能（`dev` 占位可工作）。

## Open Questions

- 首个 release 版本号 `v0.1.0` 还是 `v1.0.0`？倾向 `v0.1.0`（Phase 3 刚完成，输出契约仍在演进，未达 1.0 稳定）——留待打 tag 时定。
