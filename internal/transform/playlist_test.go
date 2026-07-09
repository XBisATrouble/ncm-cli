package transform

import (
	"encoding/json"
	"testing"
)

func TestPlaylistsFromUser_WithMore(t *testing.T) {
	raw := json.RawMessage(`{"more":true,"playlist":[
		{"id":1,"name":"pl1","trackCount":10,"creator":{"userId":100,"nickname":"u"},"specialType":0}
	]}`)
	list, hasMore, e := PlaylistsFromUser(raw, "100")
	if e != nil {
		t.Fatalf("不应报错: %v", e)
	}
	if len(list) != 1 {
		t.Fatalf("歌单数: got %d want 1", len(list))
	}
	if !hasMore {
		t.Fatalf("has_more: got false want true")
	}
	if !list[0].IsOwn {
		t.Fatalf("uid=100 创建的歌单 is_own 应为 true")
	}
}

func TestPlaylistsFromUser_MoreFalse(t *testing.T) {
	raw := json.RawMessage(`{"more":false,"playlist":[]}`)
	_, hasMore, e := PlaylistsFromUser(raw, "1")
	if e != nil {
		t.Fatalf("不应报错: %v", e)
	}
	if hasMore {
		t.Fatalf("has_more: got true want false")
	}
}

func TestPlaylistsFromUser_MoreMissingFallbackFalse(t *testing.T) {
	// more 字段缺失 → 回退 false：/user/playlist 是 limit+1 模式，returned==limit 恒真不可用（design D3）。
	raw := json.RawMessage(`{"playlist":[
		{"id":1,"name":"pl1","trackCount":5,"creator":{"userId":200,"nickname":"u2"},"specialType":0}
	]}`)
	_, hasMore, e := PlaylistsFromUser(raw, "1")
	if e != nil {
		t.Fatalf("缺失 more 不应报错: %v", e)
	}
	if hasMore {
		t.Fatalf("more 缺失应回退 false, got true")
	}
}

func TestPlaylistsFromUser_SpecialTypeOwn(t *testing.T) {
	// specialType==5（红心歌单）is_own=true，即使 creator 非当前用户。
	raw := json.RawMessage(`{"more":false,"playlist":[
		{"id":1,"name":"喜欢的音乐","trackCount":3,"creator":{"userId":999,"nickname":"other"},"specialType":5}
	]}`)
	list, _, e := PlaylistsFromUser(raw, "100")
	if e != nil {
		t.Fatalf("不应报错: %v", e)
	}
	if !list[0].IsOwn {
		t.Fatalf("红心歌单 specialType=5 is_own 应为 true")
	}
}
