## Why

Phase 1 已串通完整只读链路，但 ncm-cli 的核心价值——「整理歌单、整理账号」——全在写操作侧，目前一条都没有。写操作对 Agent 有真实副作用（改用户账号数据），必须先立起一套安全模型（ROADMAP 明确列为「待定」项），再落地首批写命令；且 Phase 3 的重排亮点（`playlist reorder-songs`）已声明依赖本 change 的安全模型，本 change 是它的前置。

## What Changes

- **引入写操作副作用安全模型**（敲定 ROADMAP「待定」项的具体形态）：
  - 写命令成功输出在 `data` 内带 `"mutating": true` 标记，Agent 据此识别「这条命令改了我的账号」。
  - 写命令默认拒绝执行，必须显式带 `--confirm`（预声明式，非交互 y/n 弹窗——Agent 无法回车会卡死）；缺失时返回机器可读错误。
  - 写命令支持 `--dry-run`：只回显「将要执行的操作」，不发写请求、不需 `--confirm`，供 Agent 预览。
- **client 层扩展写请求能力**：当前仅 `Get`，新增 `Post`（承载写端点），复用既有上游响应解析与 `code 301/302 → NOT_LOGGED_IN` 逻辑。
- **playlist 写命令**：`create` / `delete` / `add-song` / `remove-song`。
- **like 写命令**：`like` / `unlike`（喜欢 / 取消喜欢红心）。
- **新增写操作错误场景**：未带 `--confirm`（`INVALID_ARGUMENT`）、写操作需登录（复用 `NOT_LOGGED_IN`）。

Non-goals：
- `playlist reorder-songs` / `reorder`、改名/描述/标签（Phase 3）。
- like 垃圾桶（trash）——Phase 4 behavior 域一并处理。
- 云盘、签到、打卡（Phase 4）。
- 交互式确认 / viper 配置文件（安全模型定为 `--confirm` 预声明，零新依赖）。
- 上游写端点的实测联调（本 change 不实测，具体路径/参数在 design 标注为待确认，apply 阶段核对）。

## Capabilities

### New Capabilities
- `playlist-write`: 歌单写操作能力域，本 change 落地 `create` / `delete` / `add-song` / `remove-song` 四个 requirement；Phase 3 的重排等写操作后续在此 capability 内补齐，共用本 change 的安全模型。
- `like-write`: 红心歌曲写操作能力域，落地 `like` / `unlike`。

### Modified Capabilities
- `cli-foundation`: 从「纯只读契约」扩展出写操作安全模型——新增 `mutating` 标记、`--confirm` 预声明、`--dry-run` 预览三项跨命令通用约定，以及 client 写请求（`Post`）能力。

## Impact

- 新代码：`cmd/playlist.go`（追加 4 个写子命令）、`cmd/like.go`（追加 like/unlike）、`internal/client/client.go`（新增 `Post`）、`internal/client/playlist.go` + `like.go`（写端点封装）；可能新增 `cmd` 层写操作公共辅助（confirm/dry-run flag 注册与校验、mutating 输出包裹）。
- 契约：新增写操作输出形态（`data.mutating=true`），错误模型不变（复用现有四类 code）；`--confirm`/`--dry-run` 成为写命令通用 flag。
- 依赖：无新增第三方依赖（cobra + 标准库）。上游依赖 NeteaseCloudMusicApi Enhanced 的写端点（登录态由上游服务端保管，CLI 不管理 cookie）。
- 下游：Phase 3 `playlist-reorder-songs` 依赖本 change 落地的安全模型与 `playlist-write` capability。
