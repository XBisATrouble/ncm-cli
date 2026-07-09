package cmd

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"
)

// captureStdout 临时把 os.Stdout 重定向到管道，返回执行 fn 期间的 stdout 输出。
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	done := make(chan string)
	go func() {
		var b bytes.Buffer
		_, _ = io.Copy(&b, r)
		done <- b.String()
	}()
	fn()
	w.Close()
	os.Stdout = old
	return <-done
}

// assertVersionJSON 断言输出是 {"data":{"version","commit","date"}} 包裹，
// 且未注入时为 dev/none/unknown。
func assertVersionJSON(t *testing.T, out string) {
	t.Helper()
	out = strings.TrimSpace(out)
	var wrap struct {
		Data struct {
			Version string `json:"version"`
			Commit  string `json:"commit"`
			Date    string `json:"date"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &wrap); err != nil {
		t.Fatalf("输出非合法 JSON 包裹: %v, got %q", err, out)
	}
	if wrap.Data.Version != "dev" {
		t.Fatalf("version: got %q want dev", wrap.Data.Version)
	}
	if wrap.Data.Commit != "none" {
		t.Fatalf("commit: got %q want none", wrap.Data.Commit)
	}
	if wrap.Data.Date != "unknown" {
		t.Fatalf("date: got %q want unknown", wrap.Data.Date)
	}
}

func TestVersionSubcommand(t *testing.T) {
	out := captureStdout(t, func() {
		_ = versionCmd.RunE(versionCmd, nil)
	})
	assertVersionJSON(t, out)
}

func TestVersionFlag(t *testing.T) {
	// --version 经 SetVersionTemplate 输出同款 JSON，而非 cobra 默认纯文本。
	out := captureStdout(t, func() {
		rootCmd.SetArgs([]string{"--version"})
		_ = rootCmd.Execute()
	})
	assertVersionJSON(t, out)
	// 确保不是 cobra 默认的 `ncm-cli version dev` 纯文本。
	if strings.HasPrefix(strings.TrimSpace(out), "ncm-cli version ") {
		t.Fatalf("输出了 cobra 默认纯文本，应为 JSON: %q", out)
	}
}

func TestVersionFunc(t *testing.T) {
	v := Version()
	if v.Version != "dev" || v.Commit != "none" || v.Date != "unknown" {
		t.Fatalf("Version() 默认值: got %+v want dev/none/unknown", v)
	}
}
