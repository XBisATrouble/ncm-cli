## Context

`playlist add-song` / `remove-song` 当前在 `cmd/playlist.go` 把 `--song-ids` 原样透传给 `client.PlaylistTracks`（`internal/client/playlist.go:67`），client 再 `strings.Join` 逗号分隔发上游。上游 `/playlist/tracks` `op=add` 多首时逐首 prepend 到歌单头部——已实测（spike，上游 `106.54.246.136:3000`，登录态有效）：

- 传 `[a,b]` 到空歌单 → 歌单 `[b,a]`（新歌之间反转）
- 传 `[c,d]` 到已有 `[b,a]` → 歌单 `[d,c,b,a]`（新歌之间反转 + 新歌全在头部 + 旧歌相对序不变）

故 Agent 按直觉传正序必然得到反序，且非空追加时新歌不会到尾部。同批遭遇还暴露：登录态失效时上游返回 `body.code=200` 但不落盘，`ensureTracksOK`（`client.go:148`）放行，cmd 输出 `mutating:true` 假成功；`add-song`/`remove-song` 用 `--pid` 而 `delete` 用 `--id`，命名不一致。

约束：
- 三层链路（CLAUDE.md）：client 只管 HTTP、如实透传 raw，不做入参改写；cmd 管编排。
- `renderMutation`（`cmd/write.go:42`）全局共用，`mutating`/`dry_run` 字段为全量写命令契约，不能改。
- 写命令受 `guardWrite` 三态门控（`--confirm`/`--dry-run`）。

## Goals / Non-Goals

**Goals:**
- `add-song` 传正序得正序（新歌之间），对 Agent 完全透明，无需读文档。
- 输出显式留痕实际写入顺序（`written_order`/`order`），Agent 可从输出核对。
- 揭示 `mutating:true` 假成功语义，引导 Agent 用 `playlist get` 的 `track_count` 交叉确认。
- 命名统一 `--id` 为主，`--pid` 向后兼容 alias。

**Non-Goals:**
- 不解决非空追加「新歌到尾部」——上游 prepend 限制，需 add 后 reorder 兜底（三步写 + 读缓存风险），本 change 不引入；以 help + 输出明示限制，引导 `reorder-songs`。
- 不真正探测/根治登录态失效静默失败——只做诚实化 `hint` 提示；可选 spike task 探测失效 raw 是否有可区分信号。
- 不改 `internal/client`、`internal/transform` 层。

## Decisions

### D1：反转放 cmd 层，不放 client
反转是「add-song 这个命令对用户的承诺」（传正序得正序），属编排语义；client 职责是如实透传上游 raw，做入参改写会污染所有调用者（含未来 reorder 流程）。`remove-song` 顺序无关，不反转。
- **Alternatives**：放 client 层 `PlaylistTracks`——会让所有调用者自动反转，语义不清，且 reorder-songs 走另一端点不从此函数过，反转归属混乱。否决。

### D2：默认反转 + `--no-reverse` 逃生口
默认对 99% Agent 友好（按字面传正序）；`--no-reverse` 给「已手动反序」的知情者逃生口，避免双重反转。单首反转无影响，代码统一反转无需特判。
- **Alternatives**：纯文档/help 提示让调用方自己反序——Agent 不读 help 文本，正是踩坑成因，否决；显式 `--order=preserve|natural` 枚举——过度设计，Agent 都用默认，否决。

### D3：只承诺「新歌之间顺序」，不引入 reorder 兜底
spike 证实非空追加新歌全在头部。reorder 兜底需 add → 读 track/all → reorder 三步，且 add 后立即读踩陷阱⑩读缓存（可能读到 stale 列表，reorder 写回反而丢歌），复杂度与风险不匹配本 change 的「修正顺序坑」目标。help 明示限制，引导 `reorder-songs`。
- **Alternatives**：add 后 reorder 兜底保证到尾部——复杂 + 缓存风险，否决（留后续 change）。

### D4：`--id` 主 flag + `--pid` alias 绑同一变量
cobra 注册两个 flag 绑同一 `*string`，`--pid` 向后兼容。输出侧 `pid` 字段保留不变（既有消费者依赖），只新增 `written_order`/`order`/`hint`。
- **Alternatives**：统一改 `--id` 删 `--pid`——破坏已有 Agent 调用，否决。

### D5：`hint` 字段不动 `mutating`
`renderMutation` 全局共用，改 `mutating` 影响所有写命令契约。`hint` 为 `add-song`/`remove-song` 专属附加字段，真实执行（非 dry-run）时注入。
- **Alternatives**：把 `mutating` 改名 `accepted`——破坏全量写命令契约，否决；写前 `/login/status` 探测——每次写多一次调用且 status 也可能缓存，否决。

### D6：`--id` 与 `--pid` 同时给值不同时
绑同一 `*string` 后，cobra 按解析顺序后者覆盖前者，两者值不同时行为不确定。决定：help 说明两者等价、任给其一即可；不特判冲突（YAGNI，实际不会发生）。

## Risks / Trade-offs

- **[上游改变 prepend 行为]** → 默认反转修正会反向出错。**缓解**：`--no-reverse` 逃生口 + `written_order` 留痕让 Agent 可核对实际发上游顺序；`reorder-songs` 作为顺序最终兜底。
- **[非空追加新歌在头部，Agent 期望尾部]** → 本 change 不解决。**缓解**：`--song-ids` help + 输出 `order:"preserved"` 明示限制，引导 `reorder-songs`。已知限制。
- **[`hint` 是提示非根治]** → 静默失败仍可能发生。**缓解**：`hint` 引导 Agent 用 `playlist get` 的 `track_count` 交叉确认；可选 spike task 探测失效 raw 增强 `ensureTracksOK`。
- **[`--id`/`--pid` 同给值不同]** → 后者覆盖，行为不确定。**缓解**：help 说明等价，实际不会发生（D6）。

## Migration Plan

- 纯客户端改动，无需上游迁移。
- `--pid` 保留 alias，旧 Agent 调用不受影响；`mutating`/`dry_run` 字段不变；新增字段为附加，不破坏既有消费者。
- 回滚：revert `cmd/playlist.go` 即可，无数据/状态迁移。

## Open Questions

- **失效时上游 raw 有无可区分信号？** spike（task 6.1）已查 `api-enhanced` 源码 `module/playlist_tracks.js`：该端点透传 netease `/api/playlist/manipulate/tracks` 的响应，`body.code` 即 netease 业务码。结论：
  - **可拦截的失效**（非本人歌单/已删除 pid/重复 add 等）→ netease 返回非 200 码（如 `512`「收藏失败」、`502`「歌曲重复」），`ensureTracksOK`（`client.go:148`）已将其映射为 `UPSTREAM_ERROR` 拦截，无需增强。
  - **静默失败**（登录态失效但 cookie 仍被接受 / remove 后立即 add 同批的冷却去重，见 memory `ncm-cli-playlist-write-traps` ②）→ netease 返回 `body.code=200`，**raw 中无任何可区分信号**（message 亦为成功语义）。
  - 故本 change 维持 `hint` 方案，不增强 `ensureTracksOK`（无法从响应区分静默失败）。根治需写后交叉读 `playlist get` 的 `track_count`，超出本 change 范围。
