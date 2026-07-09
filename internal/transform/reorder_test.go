package transform

import (
	"testing"
)

// idsFrom 把 SortTrack 切片的 SongID 收集为字符串切片。
func idsFrom(ts []SortTrack) []string {
	out := make([]string, 0, len(ts))
	for _, t := range ts {
		out = append(out, t.SongID)
	}
	return out
}

func TestSortByAlbum_Empty(t *testing.T) {
	got, err := SortByAlbum(nil)
	if err != nil {
		t.Fatalf("空歌单不应报错: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("空歌单结果非空: %v", got)
	}
}

func TestSortByAlbum_BasicTimeline(t *testing.T) {
	// 两张专辑，各自两首；按 publishTime + cd + no 还原时间线。
	in := []SortTrack{
		{SongID: "A1", AlbumID: "100", CD: "1", No: 1, PublishTime: 2000, OrigIndex: 0},
		{SongID: "B1", AlbumID: "200", CD: "1", No: 1, PublishTime: 1000, OrigIndex: 1},
		{SongID: "B2", AlbumID: "200", CD: "1", No: 2, PublishTime: 1000, OrigIndex: 2},
		{SongID: "A2", AlbumID: "100", CD: "1", No: 2, PublishTime: 2000, OrigIndex: 3},
	}
	got, err := SortByAlbum(in)
	if err != nil {
		t.Fatalf("排序失败: %v", err)
	}
	want := []string{"B1", "B2", "A1", "A2"}
	if got := idsFrom(got); !equalSlice(got, want) {
		t.Fatalf("顺序错误: got %v want %v", got, want)
	}
}

func TestSortByAlbum_MultiDisc(t *testing.T) {
	// 同一专辑（同 publishTime + albumID）多碟：cd 升序优先于 no。
	in := []SortTrack{
		{SongID: "d2n1", AlbumID: "100", CD: "2", No: 1, PublishTime: 1000, OrigIndex: 0},
		{SongID: "d1n2", AlbumID: "100", CD: "1", No: 2, PublishTime: 1000, OrigIndex: 1},
		{SongID: "d1n1", AlbumID: "100", CD: "1", No: 1, PublishTime: 1000, OrigIndex: 2},
		{SongID: "d2n2", AlbumID: "100", CD: "2", No: 2, PublishTime: 1000, OrigIndex: 3},
	}
	got, err := SortByAlbum(in)
	if err != nil {
		t.Fatalf("排序失败: %v", err)
	}
	want := []string{"d1n1", "d1n2", "d2n1", "d2n2"}
	if got := idsFrom(got); !equalSlice(got, want) {
		t.Fatalf("多碟顺序错误: got %v want %v", got, want)
	}
}

func TestSortByAlbum_TiebreakByAlbumID(t *testing.T) {
	// 同 publishTime 不同专辑：按 album.id 数值升序聚合（100 在 200 前）。
	in := []SortTrack{
		{SongID: "B", AlbumID: "200", CD: "1", No: 1, PublishTime: 1000, OrigIndex: 0},
		{SongID: "A", AlbumID: "100", CD: "1", No: 1, PublishTime: 1000, OrigIndex: 1},
	}
	got, err := SortByAlbum(in)
	if err != nil {
		t.Fatalf("排序失败: %v", err)
	}
	want := []string{"A", "B"}
	if got := idsFrom(got); !equalSlice(got, want) {
		t.Fatalf("破平错误: got %v want %v", got, want)
	}
}

func TestSortByAlbum_NoAlbumToTail(t *testing.T) {
	// 无专辑歌曲（al.id 为 0 / 空）置尾，彼此保持原相对序。
	in := []SortTrack{
		{SongID: "NA1", AlbumID: "0", CD: "1", No: 0, PublishTime: 0, OrigIndex: 0},
		{SongID: "real", AlbumID: "100", CD: "1", No: 1, PublishTime: 1000, OrigIndex: 1},
		{SongID: "NA2", AlbumID: "", CD: "", No: 0, PublishTime: 0, OrigIndex: 2},
		{SongID: "real2", AlbumID: "100", CD: "1", No: 2, PublishTime: 1000, OrigIndex: 3},
	}
	got, err := SortByAlbum(in)
	if err != nil {
		t.Fatalf("排序失败: %v", err)
	}
	want := []string{"real", "real2", "NA1", "NA2"}
	if got := idsFrom(got); !equalSlice(got, want) {
		t.Fatalf("无专辑置尾错误: got %v want %v", got, want)
	}
}

func TestSortByAlbum_UnknownPublishTimeInMiddle(t *testing.T) {
	// 有专辑但 publishTime 未知（album get 失败）→ 排在已知之后、无专辑之前，保持原序。
	in := []SortTrack{
		{SongID: "unknown", AlbumID: "999", CD: "1", No: 1, PublishTime: 0, OrigIndex: 0},
		{SongID: "early", AlbumID: "100", CD: "1", No: 1, PublishTime: 1000, OrigIndex: 1},
		{SongID: "NA", AlbumID: "0", CD: "", No: 0, PublishTime: 0, OrigIndex: 2},
		{SongID: "late", AlbumID: "200", CD: "1", No: 1, PublishTime: 5000, OrigIndex: 3},
	}
	got, err := SortByAlbum(in)
	if err != nil {
		t.Fatalf("排序失败: %v", err)
	}
	want := []string{"early", "late", "unknown", "NA"}
	if got := idsFrom(got); !equalSlice(got, want) {
		t.Fatalf("未知 publishTime 置中错误: got %v want %v", got, want)
	}
}

func TestSortByAlbum_SetInvariant(t *testing.T) {
	in := []SortTrack{
		{SongID: "A", AlbumID: "100", CD: "1", No: 1, PublishTime: 1000, OrigIndex: 0},
		{SongID: "B", AlbumID: "200", CD: "1", No: 1, PublishTime: 2000, OrigIndex: 1},
	}
	got, err := SortByAlbum(in)
	if err != nil {
		t.Fatalf("排序失败: %v", err)
	}
	if len(got) != len(in) {
		t.Fatalf("集合数量变化: %d → %d", len(in), len(got))
	}
	seen := map[string]bool{}
	for _, t := range got {
		seen[t.SongID] = true
	}
	if !seen["A"] || !seen["B"] {
		t.Fatalf("集合不一致: %v", seen)
	}
}

func TestSortByAlbum_DuplicateIDInvariant(t *testing.T) {
	// 重复 song_id（理论上不应出现）也应保持集合一致，不被吞。
	in := []SortTrack{
		{SongID: "A", AlbumID: "100", CD: "1", No: 2, PublishTime: 1000, OrigIndex: 0},
		{SongID: "A", AlbumID: "100", CD: "1", No: 1, PublishTime: 1000, OrigIndex: 1},
	}
	got, err := SortByAlbum(in)
	if err != nil {
		t.Fatalf("重复 id 不应导致自检失败: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("重复 id 数量变化: got %d", len(got))
	}
}

func equalSlice(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
