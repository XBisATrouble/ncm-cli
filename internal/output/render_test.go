package output

import (
	"encoding/json"
	"strings"
	"testing"
)

func i64ptr(v int64) *int64 { return &v }

// pageMap 把 BuildPage 结果序列化再反序列化为 map，便于按字段断言（规避 map key 顺序）。
func pageMap(t *testing.T, p map[string]any) map[string]any {
	t.Helper()
	b, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("marshal page 失败: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("unmarshal page 失败: %v", err)
	}
	return m
}

func TestBuildPage_WithTotal(t *testing.T) {
	m := pageMap(t, BuildPage(10, 0, 10, i64ptr(271), true))
	if m["limit"] != float64(10) {
		t.Fatalf("limit: got %v want 10", m["limit"])
	}
	if m["offset"] != float64(0) {
		t.Fatalf("offset: got %v want 0", m["offset"])
	}
	if m["total"] != float64(271) {
		t.Fatalf("total: got %v want 271", m["total"])
	}
	if m["has_more"] != true {
		t.Fatalf("has_more: got %v want true", m["has_more"])
	}
	if m["next_offset"] != float64(10) {
		t.Fatalf("next_offset: got %v want 10", m["next_offset"])
	}
}

func TestBuildPage_TotalNilSerializesNull(t *testing.T) {
	p := BuildPage(30, 0, 30, nil, true)
	b, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("marshal 失败: %v", err)
	}
	// nil *int64 须序列化为 null（端点无总数）。
	if !strings.Contains(string(b), `"total":null`) {
		t.Fatalf("total 应序列化为 null, got %s", b)
	}
	m := pageMap(t, p)
	if m["total"] != nil {
		t.Fatalf("total: got %v want nil", m["total"])
	}
	if m["has_more"] != true {
		t.Fatalf("has_more: got %v want true", m["has_more"])
	}
	if m["next_offset"] != float64(30) {
		t.Fatalf("next_offset: got %v want 30", m["next_offset"])
	}
}

func TestBuildPage_HasMoreFalseAndNextOffset(t *testing.T) {
	// 末页：offset=268, returned=2 → next_offset=270, has_more=false。
	m := pageMap(t, BuildPage(3, 268, 2, i64ptr(271), false))
	if m["has_more"] != false {
		t.Fatalf("has_more: got %v want false", m["has_more"])
	}
	if m["next_offset"] != float64(270) {
		t.Fatalf("next_offset: got %v want 270 (offset+returned=268+2)", m["next_offset"])
	}
}

func TestBuildPage_IntegerMultipleBoundary(t *testing.T) {
	// 总数恰为 limit 整数倍：末页 returned==limit，has_more 由调用方传 true（误报可接受），
	// next_offset 仍正确 = offset+returned。
	m := pageMap(t, BuildPage(30, 180, 30, nil, true))
	if m["next_offset"] != float64(210) {
		t.Fatalf("next_offset: got %v want 210", m["next_offset"])
	}
	if m["limit"] != float64(30) {
		t.Fatalf("limit: got %v want 30", m["limit"])
	}
}

func TestBuildPage_TotalZeroIsNotNull(t *testing.T) {
	// 无结果：total=0（字段存在且为0），须输出 0 而非 null，与"字段缺失(null)"区分。
	p := BuildPage(30, 0, 0, i64ptr(0), false)
	b, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("marshal 失败: %v", err)
	}
	if strings.Contains(string(b), `"total":null`) {
		t.Fatalf("total=0 不应序列化为 null, got %s", b)
	}
	m := pageMap(t, p)
	if m["total"] != float64(0) {
		t.Fatalf("total: got %v want 0", m["total"])
	}
	if m["next_offset"] != float64(0) {
		t.Fatalf("next_offset: got %v want 0", m["next_offset"])
	}
}

func TestBuildPage_NoReturnedField(t *testing.T) {
	// returned 不应作为 page 字段输出（Agent 从业务数组长度获知）。
	m := pageMap(t, BuildPage(10, 0, 10, nil, true))
	if _, ok := m["returned"]; ok {
		t.Fatalf("page 不应含 returned 字段")
	}
}
