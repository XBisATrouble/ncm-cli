package transform

import (
	"encoding/json"
	"testing"
)

func TestSongsFromSearch_WithSongCount(t *testing.T) {
	raw := json.RawMessage(`{"result":{"songCount":271,"songs":[
		{"id":1,"name":"n1","ar":[{"id":11,"name":"a1"}],"al":{"id":111,"name":"al1"},"dt":1000,"fee":0,"alia":[]}
	]}}`)
	songs, total, e := SongsFromSearch(raw)
	if e != nil {
		t.Fatalf("不应报错: %v", e)
	}
	if len(songs) != 1 {
		t.Fatalf("歌曲数: got %d want 1", len(songs))
	}
	if total == nil {
		t.Fatalf("total 不应为 nil")
	}
	if *total != 271 {
		t.Fatalf("total: got %d want 271", *total)
	}
}

func TestSongsFromSearch_SongCountMissing(t *testing.T) {
	// songCount 字段缺失 → total=nil（调用方降级为 has_more=returned==limit，不报错）。
	raw := json.RawMessage(`{"result":{"songs":[
		{"id":1,"name":"n1","ar":[],"al":{},"dt":0,"fee":0,"alia":[]}
	]}}`)
	songs, total, e := SongsFromSearch(raw)
	if e != nil {
		t.Fatalf("缺失 songCount 不应报错: %v", e)
	}
	if total != nil {
		t.Fatalf("songCount 缺失时 total 应为 nil, got %v", *total)
	}
	if len(songs) != 1 {
		t.Fatalf("歌曲数: got %d want 1", len(songs))
	}
}

func TestSongsFromSearch_TotalZeroIsNotNull(t *testing.T) {
	// 无结果：songCount=0（字段存在），total=&0 而非 nil，须与"字段缺失(null)"区分。
	raw := json.RawMessage(`{"result":{"songCount":0,"songs":[]}}`)
	songs, total, e := SongsFromSearch(raw)
	if e != nil {
		t.Fatalf("不应报错: %v", e)
	}
	if total == nil {
		t.Fatalf("songCount=0 时 total 不应为 nil（须区分无结果与字段缺失）")
	}
	if *total != 0 {
		t.Fatalf("total: got %d want 0", *total)
	}
	if len(songs) != 0 {
		t.Fatalf("无结果时 songs 应为空, got %d", len(songs))
	}
}
