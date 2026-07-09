## 1. 安全模型基建（cmd 层公共辅助）

- [x] 1.1 在 `cmd`（新增 `cmd/write.go` 或扩展 `root.go`）实现 `addWriteFlags(cmd)`，统一注册 `--confirm`（bool）与 `--dry-run`（bool）
- [x] 1.2 实现 `guardWrite(cmd) (dryRun bool, e *output.Error)`：无任一 flag → 返回 `INVALID_ARGUMENT` + hint；带 `--dry-run`（含与 `--confirm` 同给）→ 返回 dryRun=true；仅 `--confirm` → 返回 dryRun=false
- [x] 1.3 实现 `renderMutation(dryRun bool, payload map[string]any)`：dry-run 时注入 `mutating:false`+`dry_run:true`，真实执行时注入 `mutating:true`，再走 `output.Render`

## 2. client 写请求能力

- [x] 2.1 抽出公共响应解析函数 `parseResp(body []byte, statusCode int) (json.RawMessage, *output.Error)`，把 `Get` 内的 HTTP 状态码判断、`code 301/302 → NOT_LOGGED_IN`、非法 JSON → `UPSTREAM_ERROR` 迁入，`Get` 改为调用它（保持行为不变）
- [x] 2.2 新增 `Post(path string, form url.Values) (json.RawMessage, *output.Error)`：`baseURL` 空校验 → `INVALID_ARGUMENT`；以 `application/x-www-form-urlencoded` POST；复用 `parseResp`
- [x] 2.3 `go build ./...` 确认 client 编译通过、Phase 1 只读命令行为未变

## 3. playlist 写命令

- [x] 3.1 `internal/client/playlist.go` 新增写端点封装：`PlaylistCreate(name)`、`PlaylistDelete(ids)`、`PlaylistTracks(op, pid, songIDs)`（op=add/del），路径/参数按 design D5 候选实现并注 TODO 待实测
- [x] 3.2 `cmd/playlist.go` 新增 `playlist create --name`：校验参数 → guardWrite → dry-run 回显 name / 真实调用 `PlaylistCreate` 并回显新 id+name → renderMutation
- [x] 3.3 `cmd/playlist.go` 新增 `playlist delete --id`（逗号分隔多 id）：guardWrite → 回显/删除 `deleted_ids`，delete 的 hint 强调不可逆
- [x] 3.4 `cmd/playlist.go` 新增 `playlist add-song --pid --song-ids`：guardWrite → `PlaylistTracks("add",...)` → 回显 pid+song_ids
- [x] 3.5 `cmd/playlist.go` 新增 `playlist remove-song --pid --song-ids`：guardWrite → `PlaylistTracks("del",...)` → 回显 pid+song_ids

## 4. like 写命令

- [x] 4.1 `internal/client/like.go` 新增 `Like(id string, like bool)` 写端点封装（路径/参数按 design D5 候选，注 TODO 待实测）
- [x] 4.2 `cmd/like.go` 新增 `like like --id`：guardWrite → `Like(id, true)` → 回显 `{id, liked:true}`
- [x] 4.3 `cmd/like.go` 新增 `like unlike --id`：guardWrite → `Like(id, false)` → 回显 `{id, liked:false}`

## 5. 验证与端点核对

- [x] 5.1 `go build ./...` 全量编译通过
- [x] 5.2 未配上游 + 各写命令 `--dry-run`：确认输出 `mutating:false`+`dry_run:true`、不发请求；无 flag 时确认 `INVALID_ARGUMENT`（可离线验证门控逻辑）
- [x] 5.3 配置上游后，以最小副作用命令实测核对端点契约：先 `like like --id <x> --confirm` 再 `like unlike --id <x> --confirm`（可自愈复原），确认 design D5 端点路径/参数正确
- [x] 5.4 依据 5.3 实测结果，修正 playlist 系列端点路径/参数（若与候选不符），并更新 design D5 表格与上游端点记忆文件
- [x] 5.5 更新 `README.md`：新增写命令用法与安全模型（`--confirm`/`--dry-run`/`mutating`）说明
