package transform

import (
	"encoding/json"
	"testing"
)

func TestRecentSongsFromResp_DataNestedAndPlayedAt(t *testing.T) {
	// 歌曲对象在 item.data（非 item.song），外层 playTime 为绝对毫秒；新版结构 ar/al/dt。
	raw := json.RawMessage(`{"data":{"total":1,"list":[{"playTime":1783653289579,"resourceType":"SONG","data":{"id":186767,"name":"天下没有不散的筵席","ar":[{"id":6458,"name":"郑钧"}],"al":{"id":18965,"name":"第三只眼"},"dt":352000,"fee":0,"alia":[]}}]}}`)
	songs, e := RecentSongsFromResp(raw)
	if e != nil {
		t.Fatalf("不应报错: %v", e)
	}
	if len(songs) != 1 {
		t.Fatalf("数量: got %d want 1", len(songs))
	}
	s := songs[0]
	if s.ID != "186767" {
		t.Errorf("id: got %q want 186767（须为 string）", s.ID)
	}
	if s.Name != "天下没有不散的筵席" {
		t.Errorf("name: got %q", s.Name)
	}
	if len(s.Artists) != 1 || s.Artists[0].ID != "6458" || s.Artists[0].Name != "郑钧" {
		t.Errorf("artists: %+v", s.Artists)
	}
	if s.Album.ID != "18965" {
		t.Errorf("album.id: got %q", s.Album.ID)
	}
	if s.DurationMs != 352000 {
		t.Errorf("duration_ms: got %d", s.DurationMs)
	}
	if s.Fee != "free" {
		t.Errorf("fee: got %q want free", s.Fee)
	}
	if s.PlayedAt != 1783653289579 {
		t.Errorf("played_at: got %d want 1783653289579（绝对毫秒换算）", s.PlayedAt)
	}
}

func TestUserRecordFromResp_Week(t *testing.T) {
	raw := json.RawMessage(`{"code":200,"weekData":[{"playCount":12,"score":100,"song":{"id":473441409,"name":"空港曲","ar":[{"id":5073,"name":"宋冬野"}],"al":{"id":35419078,"name":"空港曲"},"dt":300288,"fee":8,"alia":[]}}]}`)
	items, e := UserRecordFromResp(raw)
	if e != nil {
		t.Fatalf("不应报错: %v", e)
	}
	if len(items) != 1 {
		t.Fatalf("数量: got %d want 1", len(items))
	}
	it := items[0]
	if it.PlayCount != 12 {
		t.Errorf("play_count: got %d want 12", it.PlayCount)
	}
	if it.Score != 100 {
		t.Errorf("score: got %d want 100", it.Score)
	}
	if it.Song.ID != "473441409" {
		t.Errorf("song.id: got %q（须为 string）", it.Song.ID)
	}
	if it.Song.Fee != "nonmember" {
		t.Errorf("song.fee: got %q want nonmember（fee 8）", it.Song.Fee)
	}
}

func TestUserRecordFromResp_All(t *testing.T) {
	// type=0 时上游返回 allData（weekData 缺失），取 allData 归一。
	raw := json.RawMessage(`{"code":200,"allData":[{"playCount":5,"score":80,"song":{"id":1,"name":"n","ar":[],"al":{},"dt":0,"fee":0,"alia":[]}}]}`)
	items, e := UserRecordFromResp(raw)
	if e != nil {
		t.Fatalf("不应报错: %v", e)
	}
	if len(items) != 1 {
		t.Fatalf("数量: got %d want 1", len(items))
	}
	if items[0].PlayCount != 5 {
		t.Errorf("play_count: got %d want 5", items[0].PlayCount)
	}
}

func TestSubAlbumsFromResp_ArtistsSlimAndIDString(t *testing.T) {
	// artists 是冗余旧版歌手对象（含 img1v1Id/picId），须瘦身只取 id+name；id 转 string。
	raw := json.RawMessage(`{"code":200,"count":186,"hasMore":true,"data":[{"id":2508246,"name":"脚步声阵阵","artists":[{"img1v1Id":18686200114669624,"picId":0,"albumSize":0,"musicSize":0,"name":"美好药店","id":12258,"img1v1Url":"x"}],"size":9,"subTime":1783636030626}]}`)
	albums, count, hasMore, e := SubAlbumsFromResp(raw)
	if e != nil {
		t.Fatalf("不应报错: %v", e)
	}
	if count != 186 || !hasMore {
		t.Errorf("count/hasMore: got %d/%v want 186/true", count, hasMore)
	}
	if len(albums) != 1 {
		t.Fatalf("数量: got %d want 1", len(albums))
	}
	a := albums[0]
	if a.ID != "2508246" {
		t.Errorf("id: got %q（须为 string）", a.ID)
	}
	if len(a.Artists) != 1 || a.Artists[0].ID != "12258" || a.Artists[0].Name != "美好药店" {
		t.Errorf("artists 须瘦身只留 id+name: %+v", a.Artists)
	}
	if a.TrackCount != 9 {
		t.Errorf("track_count: got %d want 9（上游 size）", a.TrackCount)
	}
	if a.SubTime != 1783636030626 {
		t.Errorf("sub_time: got %d", a.SubTime)
	}
}

func TestSubArtistsFromResp_Empty(t *testing.T) {
	// 空账号 count=0，返回空数组不报错。
	raw := json.RawMessage(`{"code":200,"count":0,"hasMore":false,"data":[]}`)
	artists, count, hasMore, e := SubArtistsFromResp(raw)
	if e != nil {
		t.Fatalf("不应报错: %v", e)
	}
	if count != 0 || hasMore {
		t.Errorf("count/hasMore: got %d/%v want 0/false", count, hasMore)
	}
	if len(artists) != 0 {
		t.Errorf("空账号应返回空数组, got %d", len(artists))
	}
}

func TestSubArtistsFromResp_WithSample(t *testing.T) {
	// artist/sublist 空账号无样本，歌手对象结构参照 /simi/artist（旧版歌手对象含 musicSize/albumSize）。
	raw := json.RawMessage(`{"code":200,"count":1,"hasMore":false,"data":[{"name":"Lonely China Day","id":11957,"musicSize":52,"albumSize":6,"picId":1,"img1v1Id":2,"alias":["寂寞.夏.日"]}]}`)
	artists, _, _, e := SubArtistsFromResp(raw)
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
	if a.MusicSize != 52 || a.AlbumSize != 6 {
		t.Errorf("music/album size: got %d/%d want 52/6", a.MusicSize, a.AlbumSize)
	}
}
