## Why

Agent 用 `playlist add-song` 建歌单时几乎必然踩「歌曲顺序写反」坑：上游 `/playlist/tracks` `op=add` 多首时逐首 prepend 到歌单头部，传入 `[a,b,c]` 歌单变 `[c,b,a]`（100% 复现，已实测，见 memory `ncm-cli-playlist-write-traps`）。命令 flag 语义是直觉的，但实际行为相反，Agent 不会读 CLAUDE.md 陷阱清单，按字面传正序必然得到反序。同批使用遭遇还暴露两个写操作语义坑：登录态失效时 `mutating:true` 假成功静默不落盘；`add-song`/`remove-song` 用 `--pid` 而 `delete` 用 `--id`，命名不一致易传错。本 change 一次性修正这三个 playlist 写操作语义坑。

## What Changes

### 顺序修正（`playlist add-song`）

- `playlist add-song` SHALL 在 cmd 层默认将 `--song-ids` 反转后发往上游，保证「传正序得正序」（单首反转无影响）；反转逻辑放 cmd 层，`internal/client` 保持如实透传上游 raw 不做入参改写。
- 新增 `--no-reverse` flag：当调用方已手动按反序传入时，加此 flag 跳过反转，原样发上游。
- 输出 SHALL 新增 `written_order`（实际发往上游的 song_id 顺序，即反转后的数组）与 `order: "preserved"` 标记，让 Agent 从输出即可看出实际写入顺序。
- `--song-ids` flag help SHALL 明示：默认保证「新歌之间顺序 = 传入顺序」；非空追加时新歌会出现在歌单头部（上游 prepend 限制，已实测），若需追加到尾部须改用 `playlist reorder-songs`。
- `playlist remove-song` 不反转（删除顺序无关），顺序语义不变。

### 静默失败提示（`playlist add-song` / `playlist remove-song`）

- `add-song` / `remove-song` 真实执行（非 dry-run）的输出 SHALL 新增 `hint` 字段，提示 `mutating:true` 仅代表请求被上游接受、不代表已实际落盘；登录态失效时上游可能返回 `body.code=200` 但静默不写入，可用 `playlist get` 的 `track_count` 交叉确认。
- 不改动 `renderMutation` 的 `mutating`/`dry_run` 字段（全局写命令共用，破坏会影响全量写命令契约）；`hint` 为 add-song/remove-song 专属附加字段。

### 命名统一（`playlist add-song` / `playlist remove-song`）

- `add-song` / `remove-song` SHALL 以 `--id` 为目标歌单 id 的主 flag，`--pid` 保留为 alias 绑同一变量，向后兼容已有 Agent 调用。`--id` 与 `--pid` 等价，同时给出时取其一即可。

### 不变项

- 所有写命令仍受 `--confirm` / `--dry-run` 三态门控（`guardWrite`），`mutating`/`dry_run` 标记语义不变。
- `internal/client/playlist.go` 的 `PlaylistTracks` 不改入参语义（仍接收调用方给定的 `songIDs` 顺序），反转职责归于 cmd。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `playlist-write`: `歌单添加歌曲` Requirement 新增默认反转 + `--no-reverse` + 输出 `written_order`/`order` + `hint` + `--id` 主 flag（`--pid` alias）；`歌单移除歌曲` Requirement 新增 `hint` + `--id` 主 flag（`--pid` alias），顺序语义不变。

## Impact

- **Specs**: `playlist-write`（Modified，改动 `歌单添加歌曲` 与 `歌单移除歌曲` 两个 Requirement）。
- **代码**:
  - `cmd/playlist.go`：`playlistAddSongCmd` / `playlistRemoveSongCmd` 的 RunE（反转逻辑、输出 payload 新增字段）、`init()` flag 注册（`--no-reverse`、`--id` + `--pid` alias）。
  - `cmd/write.go`：不改（`renderMutation` 保持，`hint` 在 cmd payload 层注入）。
  - `internal/client/playlist.go`、`internal/transform/playlist.go`：不改（client 如实透传，反转在 cmd）。
- **向后兼容**：`--pid` 保留为 alias；`mutating`/`dry_run` 字段不变；`written_order`/`order`/`hint` 为附加字段，不破坏既有消费者。
- **关联**：memory `ncm-cli-playlist-write-traps`、项目 `CLAUDE.md` 陷阱清单（非空追加 prepend 限制须补入）。
