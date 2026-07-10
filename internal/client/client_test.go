package client

import (
	"encoding/json"
	"testing"

	"ncm-cli/internal/output"
)

func TestParseResp_432SemanticError(t *testing.T) {
	// /recommend/songs/dislike 不在今日池 → HTTP 432 + {code:432,message:"今日暂无更多推荐"}。
	// 须识别为语义错误而非笼统 UPSTREAM_ERROR。
	body := []byte(`{"code":432,"message":"今日暂无更多推荐"}`)
	_, e := parseResp(body, 432)
	if e == nil {
		t.Fatal("432 应返回错误")
	}
	if e.Code != output.CodeNoMoreRecommendation {
		t.Errorf("code: got %q want NO_MORE_RECOMMENDATION（非 UPSTREAM_ERROR）", e.Code)
	}
	if e.Message != "今日暂无更多推荐" {
		t.Errorf("message: got %q want 携带上游 message", e.Message)
	}
}

func TestParseResp_432FallbackMessage(t *testing.T) {
	// 432 但 body 无 message → 用 fallback，仍是 NO_MORE_RECOMMENDATION。
	body := []byte(`{"code":432}`)
	_, e := parseResp(body, 432)
	if e == nil {
		t.Fatal("432 应返回错误")
	}
	if e.Code != output.CodeNoMoreRecommendation {
		t.Errorf("code: got %q", e.Code)
	}
	if e.Message != "今日暂无更多推荐" {
		t.Errorf("fallback message: got %q", e.Message)
	}
}

func TestParseResp_404NotFound(t *testing.T) {
	_, e := parseResp([]byte(`{}`), 404)
	if e == nil || e.Code != output.CodeNotFound {
		t.Errorf("404 应映射 NOT_FOUND, got %v", e)
	}
}

func TestParseResp_500UpstreamError(t *testing.T) {
	_, e := parseResp([]byte(`{}`), 500)
	if e == nil || e.Code != output.CodeUpstreamError {
		t.Errorf("500 应映射 UPSTREAM_ERROR, got %v", e)
	}
}

func TestParseResp_200PassThrough(t *testing.T) {
	raw, e := parseResp([]byte(`{"code":200,"data":[]}`), 200)
	if e != nil {
		t.Fatalf("200 不应报错: %v", e)
	}
	var probe struct {
		Code int `json:"code"`
	}
	json.Unmarshal(raw, &probe)
	if probe.Code != 200 {
		t.Errorf("200 响应应原样透传, got code %d", probe.Code)
	}
}
