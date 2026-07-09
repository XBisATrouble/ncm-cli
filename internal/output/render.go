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

// BuildPage 构造统一的分页元信息子对象 {limit, offset, total, has_more, next_offset}，
// 供 list 类命令（search / playlist list / playlist tracks）包裹进 data。
// total 为 nil 时序列化为 null（端点无总数，或上游 total 字段缺失）；next_offset 统一为
// offset+returned，与 total 有无无关；returned 不作为字段输出（调用方可从业务数组长度获知）。
// hasMore 由调用方按端点取数规则算好传入（search=offset+returned<total；playlist
// tracks=returned==limit；playlist list=上游 more），本函数不染指推导。
func BuildPage(limit, offset, returned int, total *int64, hasMore bool) map[string]any {
	return map[string]any{
		"limit":       limit,
		"offset":      offset,
		"total":       total,
		"has_more":    hasMore,
		"next_offset": offset + returned,
	}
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
