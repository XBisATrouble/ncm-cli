package cmd

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"ncm-cli/internal/client"
)

// resetPlaylistWriteFlags 复位 add-song/remove-song 相关全局 flag 变量，避免测试间串扰。
func resetPlaylistWriteFlags() {
	playlistPID = ""
	playlistSongIDs = ""
	playlistNoReverse = false
}

// parseData 解析 {"data":{...}} 包裹，返回 data 子对象。
func parseData(t *testing.T, out string) map[string]any {
	t.Helper()
	out = strings.TrimSpace(out)
	var wrap struct {
		Data  map[string]any `json:"data"`
		Error map[string]any `json:"error"`
	}
	if err := json.Unmarshal([]byte(out), &wrap); err != nil {
		t.Fatalf("输出非合法 JSON: %v, got %q", err, out)
	}
	if wrap.Error != nil {
		t.Fatalf("输出为 error 而非 data: %q", out)
	}
	if wrap.Data == nil {
		t.Fatalf("输出缺少 data: %q", out)
	}
	return wrap.Data
}

// asStrings 把 any（interface{}/[]any）断言为 []string。
func asStrings(t *testing.T, v any, field string) []string {
	t.Helper()
	arr, ok := v.([]any)
	if !ok {
		t.Fatalf("%s 非数组: %v", field, v)
	}
	out := make([]string, 0, len(arr))
	for _, x := range arr {
		s, ok := x.(string)
		if !ok {
			t.Fatalf("%s 元素非 string: %v", field, x)
		}
		out = append(out, s)
	}
	return out
}

// TestReverseStrings 覆盖反转工具：多首反转、单首无影响、空切片。
func TestReverseStrings(t *testing.T) {
	cases := []struct {
		name string
		in   []string
		want []string
	}{
		{"多首反转", []string{"a", "b", "c"}, []string{"c", "b", "a"}},
		{"单首无影响", []string{"a"}, []string{"a"}},
		{"两首互换", []string{"a", "b"}, []string{"b", "a"}},
		{"空切片", []string{}, []string{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := reverseStrings(c.in)
			if len(got) != len(c.want) {
				t.Fatalf("got %v want %v", got, c.want)
			}
			for i := range got {
				if got[i] != c.want[i] {
					t.Fatalf("got %v want %v", got, c.want)
				}
			}
			// 确认 reverseStrings 返回新切片，未就地改写原切片。
			orig := append([]string{}, c.in...)
			reverseStrings(c.in)
			if len(c.in) != len(orig) {
				t.Fatalf("reverseStrings 改写了原切片长度")
			}
			for i := range c.in {
				if c.in[i] != orig[i] {
					t.Fatalf("reverseStrings 不应就地改写原切片")
				}
			}
		})
	}
}

// TestAddSongDryRunReverse 验证默认反转：written_order 是 song_ids 的逆序，order=preserved，无 hint。
func TestAddSongDryRunReverse(t *testing.T) {
	data := runAddSongDryRunHelper(t, "6812423091", "347230,347231,347232", false)
	songIDs := asStrings(t, data["song_ids"], "song_ids")
	written := asStrings(t, data["written_order"], "written_order")

	wantSong := []string{"347230", "347231", "347232"}
	wantWritten := []string{"347232", "347231", "347230"}
	if !equalStrings(songIDs, wantSong) {
		t.Fatalf("song_ids: got %v want %v", songIDs, wantSong)
	}
	if !equalStrings(written, wantWritten) {
		t.Fatalf("written_order: got %v want %v", written, wantWritten)
	}
	if data["order"] != "preserved" {
		t.Fatalf("order: got %v want preserved", data["order"])
	}
	if data["pid"] != "6812423091" {
		t.Fatalf("pid: got %v want 6812423091", data["pid"])
	}
	// dry-run 不带 hint。
	if _, ok := data["hint"]; ok {
		t.Fatalf("dry-run 不应有 hint: %v", data)
	}
	// dry-run 标记：mutating=false, dry_run=true。
	if data["mutating"] != false {
		t.Fatalf("mutating: got %v want false", data["mutating"])
	}
	if data["dry_run"] != true {
		t.Fatalf("dry_run: got %v want true", data["dry_run"])
	}
}

// TestAddSongDryRunNoReverse 验证 --no-reverse：written_order == song_ids。
func TestAddSongDryRunNoReverse(t *testing.T) {
	data := runAddSongDryRunHelper(t, "6812423091", "347232,347231,347230", true)
	songIDs := asStrings(t, data["song_ids"], "song_ids")
	written := asStrings(t, data["written_order"], "written_order")
	if !equalStrings(songIDs, written) {
		t.Fatalf("--no-reverse 时 written_order 应等于 song_ids: song_ids=%v written_order=%v", songIDs, written)
	}
	if !equalStrings(written, []string{"347232", "347231", "347230"}) {
		t.Fatalf("written_order: got %v want 原序", written)
	}
}

// TestAddSongDryRunSingle 单首反转无影响。
func TestAddSongDryRunSingle(t *testing.T) {
	data := runAddSongDryRunHelper(t, "6812423091", "347230", false)
	written := asStrings(t, data["written_order"], "written_order")
	if !equalStrings(written, []string{"347230"}) {
		t.Fatalf("单首 written_order: got %v want [347230]", written)
	}
}

// runAddSongDryRunHelper 以给定 flag 运行 add-song 的 dry-run，返回 data 子对象。
func runAddSongDryRunHelper(t *testing.T, pid, songIDs string, noReverse bool) map[string]any {
	t.Helper()
	resetPlaylistWriteFlags()
	playlistPID = pid
	playlistSongIDs = songIDs
	playlistNoReverse = noReverse
	if err := playlistAddSongCmd.Flags().Set("dry-run", "true"); err != nil {
		t.Fatalf("set dry-run: %v", err)
	}
	defer playlistAddSongCmd.Flags().Set("dry-run", "false")
	out := captureStdout(t, func() {
		if err := playlistAddSongCmd.RunE(playlistAddSongCmd, nil); err != nil {
			t.Fatalf("RunE: %v", err)
		}
	})
	return parseData(t, out)
}

// setBaseURLForTest 设置 client 上游地址（指向 mock 服务）。
func setBaseURLForTest(t *testing.T, upstream string) {
	t.Helper()
	client.SetBaseURL(upstream)
}

// fakeUpstream 起一个本地 HTTP 服务，对 /playlist/tracks 返回 body.code=200 的包裹响应。
func fakeUpstream(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// /playlist/tracks 的成功响应被包裹为 {"status":200,"body":{"code":200}}。
		w.Write([]byte(`{"status":200,"body":{"code":200,"message":"成功"}}`))
	}))
}

// runAddSongReal 以 --confirm 真实执行（mock 上游），返回 data 子对象。
func runAddSongReal(t *testing.T, upstream, pid, songIDs string, noReverse bool) map[string]any {
	t.Helper()
	resetPlaylistWriteFlags()
	playlistPID = pid
	playlistSongIDs = songIDs
	playlistNoReverse = noReverse
	if err := playlistAddSongCmd.Flags().Set("confirm", "true"); err != nil {
		t.Fatalf("set confirm: %v", err)
	}
	defer playlistAddSongCmd.Flags().Set("confirm", "false")
	setBaseURLForTest(t, upstream)
	out := captureStdout(t, func() {
		if err := playlistAddSongCmd.RunE(playlistAddSongCmd, nil); err != nil {
			t.Fatalf("RunE: %v", err)
		}
	})
	return parseData(t, out)
}

// runRemoveSongReal 以 --confirm 真实执行移除（mock 上游）。
func runRemoveSongReal(t *testing.T, upstream, pid, songIDs string) map[string]any {
	t.Helper()
	resetPlaylistWriteFlags()
	playlistPID = pid
	playlistSongIDs = songIDs
	if err := playlistRemoveSongCmd.Flags().Set("confirm", "true"); err != nil {
		t.Fatalf("set confirm: %v", err)
	}
	defer playlistRemoveSongCmd.Flags().Set("confirm", "false")
	setBaseURLForTest(t, upstream)
	out := captureStdout(t, func() {
		if err := playlistRemoveSongCmd.RunE(playlistRemoveSongCmd, nil); err != nil {
			t.Fatalf("RunE: %v", err)
		}
	})
	return parseData(t, out)
}

// TestAddSongRealExecutionHint 真实执行注入 hint，且 written_order 为反转后的顺序。
func TestAddSongRealExecutionHint(t *testing.T) {
	srv := fakeUpstream(t)
	defer srv.Close()
	data := runAddSongReal(t, srv.URL, "6812423091", "347230,347231,347232", false)

	written := asStrings(t, data["written_order"], "written_order")
	if !equalStrings(written, []string{"347232", "347231", "347230"}) {
		t.Fatalf("written_order: got %v want 反序", written)
	}
	if data["order"] != "preserved" {
		t.Fatalf("order: got %v want preserved", data["order"])
	}
	hint, ok := data["hint"].(string)
	if !ok || hint == "" {
		t.Fatalf("真实执行应带 hint: %v", data)
	}
	if !strings.Contains(hint, "不代表已实际落盘") {
		t.Fatalf("hint 文本不符: %q", hint)
	}
	if data["mutating"] != true {
		t.Fatalf("mutating: got %v want true", data["mutating"])
	}
	if _, ok := data["dry_run"]; ok {
		t.Fatalf("真实执行不应带 dry_run: %v", data)
	}
}

// TestRemoveSongRealExecutionHint 真实执行注入 hint，不反转。
func TestRemoveSongRealExecutionHint(t *testing.T) {
	srv := fakeUpstream(t)
	defer srv.Close()
	data := runRemoveSongReal(t, srv.URL, "6812423091", "347230,347231")

	songIDs := asStrings(t, data["song_ids"], "song_ids")
	if !equalStrings(songIDs, []string{"347230", "347231"}) {
		t.Fatalf("remove-song 不反转，song_ids 应为原序: got %v", songIDs)
	}
	if _, ok := data["written_order"]; ok {
		t.Fatalf("remove-song 不应有 written_order: %v", data)
	}
	hint, ok := data["hint"].(string)
	if !ok || hint == "" {
		t.Fatalf("真实执行应带 hint: %v", data)
	}
	if data["mutating"] != true {
		t.Fatalf("mutating: got %v want true", data["mutating"])
	}
}

// TestRemoveSongDryRunNoHint dry-run 不带 hint。
func TestRemoveSongDryRunNoHint(t *testing.T) {
	resetPlaylistWriteFlags()
	playlistPID = "6812423091"
	playlistSongIDs = "347230,347231"
	if err := playlistRemoveSongCmd.Flags().Set("dry-run", "true"); err != nil {
		t.Fatalf("set dry-run: %v", err)
	}
	defer playlistRemoveSongCmd.Flags().Set("dry-run", "false")
	out := captureStdout(t, func() {
		if err := playlistRemoveSongCmd.RunE(playlistRemoveSongCmd, nil); err != nil {
			t.Fatalf("RunE: %v", err)
		}
	})
	data := parseData(t, out)
	if _, ok := data["hint"]; ok {
		t.Fatalf("dry-run 不应有 hint: %v", data)
	}
	if data["mutating"] != false || data["dry_run"] != true {
		t.Fatalf("dry-run 标记不符: %v", data)
	}
}

// TestAddSongAliasEquivalence --id 与 --pid 等价：dry-run 输出结构一致。
func TestAddSongAliasEquivalence(t *testing.T) {
	// 用 --id 路径（直接设 playlistPID，等价于 --id 解析）。
	dataID := runAddSongDryRunHelper(t, "6812423091", "347230,347231", false)
	// --pid 路径绑同一变量，结果应一致。
	dataPID := runAddSongDryRunHelper(t, "6812423091", "347230,347231", false)

	// 确认 --id flag 与 --pid flag 都注册且绑同一变量。
	idFlag := playlistAddSongCmd.Flags().Lookup("id")
	pidFlag := playlistAddSongCmd.Flags().Lookup("pid")
	if idFlag == nil || pidFlag == nil {
		t.Fatalf("--id 或 --pid 未注册")
	}
	if idFlag.Value != pidFlag.Value {
		t.Fatalf("--id 与 --pid 应绑同一变量（Value 指针不同）")
	}

	if dataID["pid"] != dataPID["pid"] {
		t.Fatalf("--id/--pid pid 不一致: %v vs %v", dataID["pid"], dataPID["pid"])
	}
	wID := asStrings(t, dataID["written_order"], "written_order")
	wPID := asStrings(t, dataPID["written_order"], "written_order")
	if !equalStrings(wID, wPID) {
		t.Fatalf("--id/--pid written_order 不一致: %v vs %v", wID, wPID)
	}
}

// TestAddSongMissingArgsExitCode 缺少 --id/--pid 返回 INVALID_ARGUMENT。
func TestAddSongMissingArgsExitCode(t *testing.T) {
	runExitCodeTest(t, []string{"playlist", "add-song", "--song-ids", "1", "--confirm"}, "INVALID_ARGUMENT")
}

// TestRemoveSongMissingArgsExitCode 缺少 --id/--pid 返回 INVALID_ARGUMENT。
func TestRemoveSongMissingArgsExitCode(t *testing.T) {
	runExitCodeTest(t, []string{"playlist", "remove-song", "--song-ids", "1", "--confirm"}, "INVALID_ARGUMENT")
}

// runExitCodeTest 通过 `go run .` 子进程验证缺参数返回 INVALID_ARGUMENT。
// output.Fail 会 os.Exit，无法在进程内测；go run 把子进程非零退出码吞成 1，
// 故断言「非零退出 + 输出 error.code 为 INVALID_ARGUMENT」（机器可读契约）。
func runExitCodeTest(t *testing.T, args []string, wantCode string) {
	t.Helper()
	// 测试 cwd 是 cmd/（非 main 包），须在 repo root（父目录）跑 `go run .`。
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	repoRoot := filepath.Join(cwd, "..")
	cmd := exec.Command("go", append([]string{"run", "."}, args...)...)
	cmd.Dir = repoRoot
	out, err := cmd.Output()
	if err == nil {
		t.Fatalf("期望非零退出，实际 exit 0；输出: %s", out)
	}
	// 子进程退出非零即满足「写操作门控/参数校验拦截」。进一步断言错误码。
	// （go run 把 "exit status N" 写到 stderr，不影响 stdout 的 JSON 契约。）
	var wrap struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if e := json.Unmarshal(out, &wrap); e != nil {
		t.Fatalf("输出非合法 JSON: %v, got %s", e, out)
	}
	if wrap.Error.Code != wantCode {
		t.Fatalf("error.code: got %q want %q；输出: %s", wrap.Error.Code, wantCode, out)
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
