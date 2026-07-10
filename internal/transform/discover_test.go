package transform

import (
	"encoding/json"
	"testing"
)

func TestDislikeReplacementFromResp_LegacySongAndPosition(t *testing.T) {
	// 成功返回 data=替补新歌（旧版结构 artists/album/duration/alias）+ position。
	raw := json.RawMessage(`{"data":{"name":"躲在夜里","id":223939,"position":10,"alias":[],"fee":1,"artists":[{"name":"戴佩妮","id":7535,"picId":0,"img1v1Id":0}],"album":{"name":"No Penn, No Gain","id":22628,"size":12},"duration":300000}}`)
	rep, e := DislikeReplacementFromResp(raw)
	if e != nil {
		t.Fatalf("不应报错: %v", e)
	}
	if rep.Song.ID != "223939" {
		t.Errorf("song.id: got %q（须为 string）", rep.Song.ID)
	}
	if rep.Song.Name != "躲在夜里" {
		t.Errorf("song.name: got %q", rep.Song.Name)
	}
	if len(rep.Song.Artists) != 1 || rep.Song.Artists[0].ID != "7535" {
		t.Errorf("artists: %+v", rep.Song.Artists)
	}
	if rep.Song.Album.ID != "22628" {
		t.Errorf("album.id: got %q", rep.Song.Album.ID)
	}
	if rep.Song.DurationMs != 300000 {
		t.Errorf("duration_ms: got %d want 300000（旧版 duration 字段）", rep.Song.DurationMs)
	}
	if rep.Song.Fee != "vip" {
		t.Errorf("fee: got %q want vip（fee 1）", rep.Song.Fee)
	}
	if rep.Position != 10 {
		t.Errorf("position: got %d want 10（被替换位置）", rep.Position)
	}
}

func TestFmTrashFromResp(t *testing.T) {
	raw := json.RawMessage(`{"songs":[],"count":0,"code":200}`)
	res, e := FmTrashFromResp(raw, "347230")
	if e != nil {
		t.Fatalf("不应报错: %v", e)
	}
	if res.ID != "347230" {
		t.Errorf("id: got %q（由调用方传入，响应不含）", res.ID)
	}
	if res.Count != 0 {
		t.Errorf("count: got %d want 0", res.Count)
	}
	if len(res.Songs) != 0 {
		t.Errorf("songs: got %d want 0", len(res.Songs))
	}
}
