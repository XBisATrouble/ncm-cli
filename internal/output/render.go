package output

import (
	"encoding/json"
	"fmt"
	"os"
)

func writeJSON(v any) {
	b, err := json.Marshal(v)
	if err != nil {
		// 序列化失败属程序级异常，降级为 UPSTREAM_ERROR。
		fmt.Printf(`{"error":{"code":"UPSTREAM_ERROR","message":"结果序列化失败: %s"}}`+"\n", err.Error())
		os.Exit(3)
	}
	fmt.Println(string(b))
}

// Render 输出成功结果：{ "data": <payload> }，exit 0。
func Render(data any) {
	writeJSON(map[string]any{"data": data})
}

// RenderRaw 输出上游原始 JSON，仍包裹在 { "data": ... } 内。
func RenderRaw(raw json.RawMessage) {
	if len(raw) == 0 {
		raw = json.RawMessage("null")
	}
	fmt.Printf("{\"data\":%s}\n", raw)
}

// Fail 输出 { "error": {...} } 并按 code 对应的退出码退出。
func Fail(e *Error) {
	errObj := map[string]any{"code": string(e.Code), "message": e.Message}
	if e.Hint != "" {
		errObj["hint"] = e.Hint
	}
	b, _ := json.Marshal(map[string]any{"error": errObj})
	fmt.Println(string(b))
	os.Exit(e.Code.ExitCode())
}

// Warn 输出人类可读警告到 stderr。用于部分降级提示（如某专辑发布时间查不到），
// 不影响 stdout 的 { "data": ... } JSON 契约，Agent 仍读 stdout。
func Warn(msg string) {
	fmt.Fprintln(os.Stderr, "warn: "+msg)
}
