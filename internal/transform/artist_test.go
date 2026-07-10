package transform

import (
	"encoding/json"
	"testing"
)

func TestSimilarArtistsFromResp_SlimAndIDString(t *testing.T) {
	// 旧版歌手结构，瘦身冗余（picId/img1v1Id），保留 alg；id 转 string。
	raw := json.RawMessage(`{"code":200,"artists":[{"name":"Lonely China Day","id":11957,"picId":109951162901320270,"img1v1Id":109951172931664540,"albumSize":6,"musicSize":52,"alias":["寂寞.夏.日"],"alg":"itembased","fansCount":19173}]}`)
	artists, e := SimilarArtistsFromResp(raw)
	if e != nil {
		t.Fatalf("不应报错: %v", e)
	}
	if len(artists) != 1 {
		t.Fatalf("数量: got %d want 1", len(artists))
	}
	a := artists[0]
	if a.ID != "11957" {
		t.Errorf("id: got %q（须为 string）", a.ID)
	}
	if a.Name != "Lonely China Day" {
		t.Errorf("name: got %q", a.Name)
	}
	if a.MusicSize != 52 || a.AlbumSize != 6 {
		t.Errorf("music/album size: got %d/%d want 52/6", a.MusicSize, a.AlbumSize)
	}
	if a.Alg != "itembased" {
		t.Errorf("alg: got %q want itembased（须保留可用 alg）", a.Alg)
	}
}

func TestSimilarArtistsFromResp_BigIDNoPrecisionLoss(t *testing.T) {
	// 网易 id 大整数，须 UseNumber 不丢精度（陷阱⑥）。
	raw := json.RawMessage(`{"code":200,"artists":[{"name":"x","id":109951166209276274,"musicSize":1,"albumSize":1,"alg":""}]}`)
	artists, e := SimilarArtistsFromResp(raw)
	if e != nil {
		t.Fatalf("不应报错: %v", e)
	}
	if artists[0].ID != "109951166209276274" {
		t.Errorf("大整数 id 须无精度丢失: got %q want 109951166209276274", artists[0].ID)
	}
}
