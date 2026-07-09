## Why

ROADMAP 关键洞察 #2：「整理歌单」的灵魂是「调整歌曲顺序」——按结构化规则批量重排（还原专辑时间线、按 BPM/年代重列）是人肉极痛、Agent 极爽的事，是写阶段的亮点。用户的原始诉求正是「把某歌单里所有歌曲按一定规则重新排序」。典型场景：陈奕迅精选歌单 108 首 / 43 张专辑，希望按专辑发布时间与专辑内顺序还原成「按专辑时间线听一遍」。这类活正是 Agent 比人肉强几个数量级的场景。Phase 2 已落地写操作安全模型（`mutating` / `--confirm` / `--dry-run`），Phase 3 是消费该模型交付「整理」价值的第一批命令。

## What Changes

- 新增 `playlist reorder-songs`（核心）：按规则重排某歌单**内**歌曲顺序并写回。首批唯一规则 `--by album`——按 `(专辑发布时间, 碟号 cd, 曲目号 no)` 升序。排序逻辑封装为纯函数式 transform，`--dry-run` 预览与写回共用。
- 新增 `playlist reorder`：调整用户账号下多个歌单**之间**的先后顺序（与 `reorder-songs` 是不同功能）。命令形态 `--order <歌单id逗号分隔序列>`。
- 新增元数据编辑三命令：`playlist rename`（改名）/ `playlist set-desc`（改描述）/ `playlist set-tags`（改标签）。
- 五条命令全部复用 Phase 2 安全模型（`mutating` 标记 / `--confirm` 预声明 / `--dry-run` 预览），本 change **不重新发明**安全模型。
- `--by` 排序键预留 `bpm` / `mood` / `era` 给后续 change，本 change 仅实现 `album`。

Non-goals：
- 其他排序键（`--by bpm` / `mood` / `era`）与多规则组合排序，留后续 change。
- 歌单增删歌、建删歌单（Phase 2 已交付）。
- 云盘管理、播放行为（Phase 4）。
- 社交 / 评论 / MV / 视频 / 电台（暂不做）。

## Capabilities

### Modified Capabilities
- `playlist-write`: 在 Phase 2 已有的建/删歌单、增删歌之上，追加「歌单内歌曲重排」「歌单间重排」「歌单元数据编辑（改名/描述/标签）」三类写 requirement，共用同一 capability 与 Phase 2 安全模型。

## Impact

- 新代码：
  - `cmd/playlist.go`：新增 `reorder-songs` / `reorder` / `rename` / `set-desc` / `set-tags` 子命令，沿用现有 `guardWrite` / `renderMutation` / `addWriteFlags` 写命令模式。
  - `internal/client/`：新增重排端点、歌单顺序端点、元数据编辑端点方法（一方法一端点）。
  - `internal/transform/`：新增可复用排序器 `SortByAlbum`（纯函数 + 单测）；扩展歌曲字段暴露 `al.id` / `cd` / `no`。
- 契约：`playlist-write` capability 新增重排与元数据编辑的输出形态——`reorder-songs` 成功 / dry-run 返回 `{mutating, song_ids:[...], tracks:[song 精简对象]}`；均带 Phase 2 的 `mutating` 标记，未带 `--confirm` 且非 dry-run 时拒绝（`INVALID_ARGUMENT` exit 2）。
- 依赖：
  - Phase 2 写安全模型（已归档，✅ 满足）。
  - **外部依赖待确认**：上游 NeteaseCloudMusicApi Enhanced 的重排端点（候选 `POST /playlist/order/update`，参数 `pid` + `tracks`）、歌单顺序端点、元数据编辑端点（`/playlist/update` 或 `/playlist/name|desc|tags/update`）。apply 前必须先在 `bin/` 下写一次性 demo 实测真实路径、方法、参数名、返回结构、登录态要求（遵循 CLAUDE.md「新接触端点先写 demo 验证」）。端点查不到或不可用时，该命令降级为仅 `--dry-run` 导出。
