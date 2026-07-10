## 1. flag 注册与命名统一

- [x] 1.1 `playlist add-song` 注册 `--id` 为目标歌单 id 主 flag（绑 `playlistPID` 变量），`--pid` 改为 alias 绑同一 `*string`（cobra 两个 flag 同一变量），向后兼容
- [x] 1.2 `playlist remove-song` 同 1.1，`--id` 主 + `--pid` alias
- [x] 1.3 `playlist add-song` 注册 `--no-reverse` bool flag（默认 false）
- [x] 1.4 校验：`--id` 与 `--pid` 均缺失时返回 `INVALID_ARGUMENT`（exit 2）；两者等价，help 说明任给其一即可

## 2. add-song 反转逻辑与输出

- [x] 2.1 `cmd/playlist.go` `playlistAddSongCmd` RunE：默认将 `songIDs` 反转后传 `client.PlaylistTracks("add", ...)`；`--no-reverse` 时原样传入。反转放 cmd 层，client 不改
- [x] 2.2 计算并注入输出 `written_order`（实际发上游的顺序，即默认反转后的数组；`--no-reverse` 时等于 `song_ids`），dry-run 与真实执行均带
- [x] 2.3 输出注入 `order: "preserved"` 标记
- [x] 2.4 真实执行（非 dry-run）注入 `hint` 字段，文本：`mutating:true 仅代表请求被上游接受，不代表已实际落盘；登录态失效时可能静默不写入，可用 playlist get 的 track_count 交叉确认`
- [x] 2.5 `--song-ids` flag help 明示：默认保证「新歌之间顺序 = 传入顺序」；非空追加时新歌在歌单头部（上游 prepend 限制），需追加到尾部用 `playlist reorder-songs`

## 3. remove-song 输出与命名

- [x] 3.1 确认 `remove-song` 不反转 `--song-ids`（删除顺序无关，保持现状）
- [x] 3.2 真实执行（非 dry-run）注入 `hint` 字段（文本同 2.4）；dry-run 不带 `hint`
- [x] 3.3 输出保留 `pid`/`song_ids`，新增 `hint` 不动既有字段

## 4. 测试

- [x] 4.1 `add-song` 反转逻辑单测：多首反转、单首无影响、`--no-reverse` 跳过反转
- [x] 4.2 `add-song`/`remove-song` 输出字段断言：`written_order`/`order` 存在（add-song）；`hint` 真实执行带、dry-run 不带
- [x] 4.3 `--id` 与 `--pid` alias 等价性测试：两者任一可执行，输出结构一致
- [ ] 4.4 真实上游回归（需登录态，可选）：`add-song` 多首后 `playlist tracks` 顺序 = 传入顺序

## 5. 文档与陷阱清单

- [x] 5.1 项目 `CLAUDE.md` 陷阱清单补「非空追加 prepend 限制」：新歌全在头部、反转只修正新歌之间顺序、追加到尾部须用 `reorder-songs`
- [x] 5.2 确认 memory `ncm-cli-playlist-write-traps` 已含非空追加三条规律（本次 explore 已更新），与 CLAUDE.md 一致

## 6. 可选 spike（不阻塞主链路）

- [x] 6.1 构造异常 pid（非本人歌单/已删除 pid）或翻 `api-enhanced` 源码，探测 `/playlist/tracks` 失效时 raw 响应有无可区分信号（message/子码）
- [x] 6.2 若有信号 → 增强 `ensureTracksOK`（`client.go:148`）拦截失效；若无 → 维持 `hint` 方案，在 design.md Open Questions 记录结论
