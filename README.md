# ncm-cli

面向 **Agent**（非人类交互）的网易云音乐命令行工具。

ncm-cli 把网易云音乐 API 转换为瘦身、可串联的结构化 JSON，专供 Agent 调用：搜歌/取详情/查歌单/整理账号。它是**纯信息层**——只做 `API → JSON` 的转换，不内置播放器（播放地址作为数据交付）；登录态与 cookie 由上游服务端保管，CLI 不做鉴权。

- **关联仓库、陷阱与开发规范**：见 [CLAUDE.md](./CLAUDE.md)
- **契约与规范**：见 [openspec/specs/](./openspec/specs/)
- **变更提案与历史**：见 [openspec/changes/](./openspec/changes/)
- **路线图与设计原则**：见 [openspec/ROADMAP.md](./openspec/ROADMAP.md)

---

## 系统全貌

```
  Agent（下游调用方）
      │  执行 CLI，读 stdout 的 { "data": ... } / { "error": ... } JSON，据 exit code 分支
      ▼
  ncm-cli ← 本仓库位于此层
      │  cmd（命令解析）→ client（HTTP 调上游）→ transform（瘦身/字段翻译）
      │  HTTP，无鉴权（登录态在上游）
      ▼
  NeteaseCloudMusicApi Enhanced（远程第三方服务，保管 cookie / 登录态）
      │  网易云私有协议
      ▼
  网易云音乐官方 API
```

### 相关仓库

本项目是独立 Go CLI，无本地姐妹项目或共享库。唯一上游为远程第三方服务：

| 角色 | 仓库 | 位置 |
|---|---|---|
| 本仓库 | `ncm-cli` | `~/GolandProjects/ncm-cli` |
| 上游服务 | `neteasecloudmusicapienhanced/api-enhanced` | https://github.com/neteasecloudmusicapienhanced/api-enhanced |

> 鉴权不在本 CLI 做：cookie / 登录态由上游服务端保管，CLI 只发无状态 HTTP 请求。上游地址由调用方经 `--upstream` 或 `NCM_UPSTREAM` 提供，不写死在代码里。

---

## 能力概览

命令范式为 gh 式 `ncm-cli <resource> <action> [flags]`：先锁定资源，再选动作。标准动词统一用 `get` / `list`，资源专属动作才另起名。选型理由见 [ROADMAP](./openspec/ROADMAP.md)。

### song / search（音乐信息，只读）

| 能力 | 说明 |
|------|------|
| `song get --id` | 歌曲详情；`--fields detail,url,lyric,lyric-word` 一次打包附属信息 |
| `song similar --id` | 相似歌曲 |
| `search --keywords` | 综合搜索；`search suggest` 搜索建议 |

### artist / album / discover（只读）

| 能力 | 说明 |
|------|------|
| `artist get / hot-songs / all-songs / albums / similar` | 歌手详情、作品、相似歌手 |
| `album get / new` | 专辑详情、新碟上架 |
| `discover daily-songs / daily-playlists / fm / new-songs / toplist` | 每日推荐、私人 FM、榜单（只读） |
| `discover dislike / fm-trash` | 日推不喜欢、FM 垃圾桶（写，不可逆） |

### playlist（歌单，读 + 写）

| 能力 | 说明 |
|------|------|
| `playlist list / get / tracks` | 用户歌单、详情、全部歌曲（只读） |
| `playlist create / delete` | 新建 / 删除歌单（写） |
| `playlist add-song / remove-song` | 增删歌曲（写） |
| `playlist reorder-songs / reorder` | 歌内重排 / 歌单间重排——**整理型 Agent 的核心亮点**（写） |
| `playlist rename / set-desc / set-tags` | 改名、描述、标签（写） |

### account / like（账号，读 + 写）

| 能力 | 说明 |
|------|------|
| `account status / detail` | 登录状态、账号详情（只读） |
| `account recent / record` | 最近播放、听歌排行（只读，推荐画像数据底座） |
| `account albums / artists` | 收藏专辑、收藏歌手（只读，推荐画像数据底座） |
| `like list` | 红心歌曲 id 列表（只读） |
| `like like / unlike` | 喜欢 / 取消喜欢（写） |

---

## 快速开始

```bash
# 构建
go build -o ncm-cli .

# 配置上游（二选一）
export NCM_UPSTREAM=http://<your-enhanced-host>:3000
# 或每条命令带 --upstream http://<host>:3000

# 版本自检（纯本地元命令，不触达上游）
./ncm-cli version     # {"data":{"version","commit","date"}}

# 只读示例
./ncm-cli search --keywords 晴天 --limit 5
./ncm-cli song get --id 186016 --fields detail,url,lyric

# 写操作：默认拒绝，须显式声明
./ncm-cli playlist add-song --pid 123 --tracks 186016,186017 --dry-run   # 仅预览
./ncm-cli playlist add-song --pid 123 --tracks 186016,186017 --confirm   # 真实执行
```

### 全局 Flag

| Flag | 默认值 | 说明 |
|------|--------|------|
| `--upstream` | 空 | 上游地址；优先于 `NCM_UPSTREAM` 环境变量 |
| `--raw` | false | 直出上游原始 JSON（跳过瘦身），仍包裹在 `{"data":...}` 内 |
| `--confirm` | false | 写命令专用：真实执行写操作 |
| `--dry-run` | false | 写命令专用：仅预览，不发写请求（优先于 `--confirm`） |

---

## 输出契约

统一 JSON 包裹，Agent 据 exit code 与 `code` 字段分支：

```
成功: { "data": <payload> }                                          exit 0
失败: { "error": { "code": <str>, "message": <str>, "hint"?: <str> } }  exit != 0
```

- `code` 为机器可读字符串：`NOT_LOGGED_IN` / `NOT_FOUND` / `INVALID_ARGUMENT` / `UPSTREAM_ERROR` / `NO_MORE_RECOMMENDATION`（日推 dislike 不在今日池）。
- 写操作 payload 额外带 `"mutating": true`；`--dry-run` 时为 `"mutating": false, "dry_run": true`。
- list 类命令（`search` / `playlist list` / `playlist tracks`）的 `data` 为 `{ "<资源>": [...], "page": {...} }`：`page` 含 `limit` / `offset` / `total`（端点无总数时为 `null`）/ `has_more` / `next_offset`，Agent 据此自驱动翻页。`--raw` 直出上游原始 JSON、不包裹 `page`；单资源命令（`song get` / `album get` / `playlist get` 等）不含 `page`。
- 字段级 schema 契约见 [openspec/specs/](./openspec/specs/)。

---

## 测试 / 开发

```bash
go build ./...
go test ./...
```

变更管理走 OpenSpec：

```bash
/opsx:explore    # 探索需求
/opsx:propose    # 生成提案与契约
/opsx:apply      # 实现
/opsx:archive    # 归档
```

---

## 发布流程

发布由 [goreleaser](https://goreleaser.com) v2 驱动，配置见 `.goreleaser.yaml`。

- **tag 触发自动发布**：推送形如 `v*` 的 git tag（如 `v0.1.0`）会触发 `.github/workflows/release.yml`，交叉编译 5 个平台归档（`linux`/`darwin` × `amd64`/`arm64` + `windows/amd64`，禁用 CGO）、生成 `checksums.txt` 与按 Conventional Commits 中文分组的 changelog，并创建 GitHub Release。版本号经 ldflags 注入二进制，`ncm-cli version` 输出对应 tag 语义版本。
- **CI 兜底**：每次 push / pull_request 触发 `.github/workflows/ci.yml` 执行 `go build ./... && go test ./...`，tag 发布前先在常规分支验证可编译、可测试。
- **手动干跑**：`workflow_dispatch` 手动触发 release workflow 时仅 snapshot 构建、上传 artifact，不创建 Release；本地可用 `goreleaser release --snapshot --clean` 同样干跑（无需 tag、不推远端）。

```bash
git tag v0.1.0 && git push origin v0.1.0   # 触发自动发布
```
