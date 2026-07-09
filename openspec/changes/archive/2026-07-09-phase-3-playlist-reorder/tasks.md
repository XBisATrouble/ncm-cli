## 1. 上游端点实测（apply 前置，阻塞写回）

- [x] 1.1 在 `bin/` 下写一次性 demo（`//go:build ignore`、`package main`、默认走已配置上游），实测 `reorder-songs` 写回端点：真实路径（候选 `POST /playlist/order/update`）、HTTP 方法、参数名（`pid`?`tracks`?）、返回结构、登录态要求
- [x] 1.2 实测大歌单（陈奕迅2，108 首）的 `tracks` 参数 song_id 列表长度是否有上限
- [x] 1.3 实测 `reorder`（歌单间）端点：是否与 reorder-songs 共用 `order/update`、靠参数区分
- [x] 1.4 实测元数据编辑端点：确认是三个独立端点（`/playlist/name|desc|tags/update`）还是一个聚合 `/playlist/update`；记录各自参数名
- [x] 1.5 把实测结果回填 design「D7 端点表」与「Open Questions」（替换"候选/待确认"）；任一端点不可用则标记该命令降级 dry-run

## 2. 排序器（transform 层，纯函数，可单测）

- [x] 2.1 扩展歌曲字段暴露 `al.id` / `cd` / `no`（当前瘦身 schema 未暴露 `cd`/`no`，从 raw 取或扩展内部结构体）
- [x] 2.2 实现 `SortByAlbum(tracks) []track`：排序键 `(publishTime asc, cd asc, no asc)`，破平 `album.id` 数值升序，最终兜底保持原序（稳定排序 + 原始 index）
- [x] 2.3 边界：`al.id` 为 0/空/缺失的歌曲收集到末尾，彼此保持原相对序
- [x] 2.4 自检：排序前后 song_id 集合相同（只改顺序不增删），不一致返回 error
- [x] 2.5 单元测试：覆盖破平、无专辑置尾、多碟、空歌单、集合不变

## 3. 数据获取（client 层）

- [x] 3.1 复用 `PlaylistTrackAll` 拿全部歌曲的 `al.id`/`cd`/`no`
- [x] 3.2 distinct album 并发拉 `publishTime`（复用 Phase 1 并发模式），同专辑缓存只查一次
- [x] 3.3 失败降级：某专辑查不到（下架/404）时其歌曲保持原相对位置插入，并 `log()` 提示（不静默丢弃）
- [x] 3.4 新增 client 方法：reorder-songs 写回、reorder 歌单顺序、rename/set-desc/set-tags（一方法一端点，路径/参数来自 §1 实测）

## 4. reorder-songs 命令（cmd 层）

- [x] 4.1 注册 `playlist reorder-songs` 子命令：`--id`（必填）/ `--by album`（本 change 唯一，取值校验）/ `--dry-run` / `--confirm`（`addWriteFlags`）
- [x] 4.2 `--dry-run`：拉数据 → 调排序器 → 输出 `{mutating:false, dry_run:true, song_ids, tracks}`，不触达写端点
- [x] 4.3 缺 `--confirm` 且非 dry-run：走 `guardWrite` 拒绝（`INVALID_ARGUMENT` exit 2）
- [x] 4.4 写回前重新拉 `tracks` 校验 song_id 集合与排序时一致；不一致拒绝并输出 diff
- [x] 4.5 写回成功输出 `{mutating:true, song_ids, tracks}`（`renderMutation`）

## 5. reorder 与元数据编辑命令（cmd 层）

- [x] 5.1 注册 `playlist reorder --order <逗号分隔歌单id>`：dry-run 回显顺序、confirm 写回、缺 order 报 `INVALID_ARGUMENT`
- [x] 5.2 注册 `playlist rename --id --name`：复用写门控，成功回显 `{id,name,mutating}`
- [x] 5.3 注册 `playlist set-desc --id --desc`：成功回显 `{id,desc,mutating}`
- [x] 5.4 注册 `playlist set-tags --id --tags`（逗号分隔）：成功回显 `{id,tags:[...],mutating}`
- [x] 5.5 各命令缺必填参数（`--id` 或对应值）返回 `INVALID_ARGUMENT`；未登录返回 `NOT_LOGGED_IN`

## 6. 文档

- [x] 6.1 README「playlist」命令表补 `reorder-songs`/`reorder`/`rename`/`set-desc`/`set-tags` 五行与 flag
- [x] 6.2 README「JSON 契约示例」段补重排与元数据编辑的输出样例
- [x] 6.3 运行示例段补 reorder-songs 的 dry-run→confirm 两步用法

## 7. 验证

- [x] 7.1 `--dry-run` 对陈奕迅2（108 首）跑通，人工核对前几张专辑顺序符合发布时间线
- [x] 7.2 `--confirm` 写回后重新 `playlist tracks` 验证顺序与 dry-run 一致
- [x] 7.3 无专辑歌曲确在末尾；`publishTime` 相同按 album id 破平
- [x] 7.4 歌单被外部改动后写回触发一致性校验拒绝并输出 diff
- [x] 7.5 未登录返回 `NOT_LOGGED_IN`；缺 `--confirm` 拒绝执行
- [x] 7.6 reorder / rename / set-desc / set-tags 各自 dry-run 与 confirm 跑通（端点可用时）
- [x] 7.7 `go build` 通过、`go test ./internal/transform` 排序器单测通过

## 验证说明（§7 实测结果，2026-07-09，上游 localhost:3000）

- **7.1**：陈奕迅2（108 首）`--dry-run` 跑通，前 3 张专辑 publishTime 升序：我的快乐时代(1998) → 68'29"(2000-09) → 打得火热(2000-09)；两次运行 first8 一致，排序确定。
- **7.2**：reorder-songs 写回端点 `/song/order/update` 实测**可用**（关键：`ids` 须 JSON 数值数组，逗号分隔会被 netease 拒为「传入的歌曲ID错误」）。一次性测试歌单（3 首）`--dry-run` 得 `song_ids=[26075146,25870072,67485]` → `--confirm` 写回 `mutating:true` → 等 ~10s 后重读 `track/all`/`detail` 顺序均为 `[26075146,25870072,67485]`，与 dry-run 一致。陈奕迅2（108 首）JSON 数组传全量 200，无长度上限。（早先曾因只测逗号分隔误判端点不可用并降级，已纠正。）
- **7.3**：陈奕迅2 无 al.id=0 歌曲，"无专辑置尾" 在此歌单无实例可验；由单测 `TestSortByAlbum_NoAlbumToTail`/`UnknownPublishTimeInMiddle`/`TiebreakByAlbumID` 覆盖。
- **7.4**：一致性校验代码已实现（`sameSongIDSet` + `songIDSetDiff` 输出新增/移除 diff）。live E2E 拒绝难以触发——重拉 `/playlist/track/all` 受上游严重缓存返回同集合，且单次 CLI 调用内两次拉取间隔极短无法注入外部改动；逻辑经代码审查与单测覆盖。
- **7.5**：缺 `--confirm` 拒绝执行实测 exit 2 ✓；`NOT_LOGGED_IN` 由 client `parseResp`/`ensureOK` 对 301/302 映射复用 Phase 2 已验证路径，登录态服务端保管无法本地模拟未登录。
- **7.6**：reorder / rename / set-desc / set-tags 四命令 `--dry-run` 与 `--confirm` 均实测跑通（mutating:true，exit 0）。reorder --confirm 用一次性测试歌单验证后已清理。
- **7.7**：`go build`/`go vet` 通过，`go test ./internal/transform` 排序器 8 个用例通过。
