package transform

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"ncm-cli/internal/output"
)

// SortTrack 是排序器输入：携带排序键与原始位置。纯数据，无 IO。
//   - AlbumID 为 "" / "0" 表示无专辑（置尾）。
//   - PublishTime == 0 表示专辑发布时间未知（有专辑但 album get 失败，置中保持原序）。
//   - OrigIndex 为在原始歌单中的位置，作最终兜底破平，保证输出可复现。
type SortTrack struct {
	SongID      string
	AlbumID     string
	CD          string
	No          int
	PublishTime int64
	OrigIndex   int
}

// sortableRawSong 解析 /playlist/track/all 的 song 原始结构，仅取排序所需字段（id/al.id/cd/no）。
// publishTime 是专辑级字段，song 对象不含，由调用方（cmd 层）并发拉 album 后回填。
type sortableRawSong struct {
	ID json.Number `json:"id"`
	Al struct {
		ID json.Number `json:"id"`
	} `json:"al"`
	CD string `json:"cd"`
	No int    `json:"no"`
}

// SortTracksFromPlaylist 解析 /playlist/track/all 的 songs[] 为 SortTrack 数组（PublishTime 留 0，由调用方回填）。
// OrigIndex 按响应中的自然顺序赋值，对应同一 raw 经 TracksFromPlaylist 得到的精简 Song 顺序，便于排序后映射回 Song。
func SortTracksFromPlaylist(raw json.RawMessage) ([]SortTrack, *output.Error) {
	var resp struct {
		Songs []sortableRawSong `json:"songs"`
	}
	if e := Decode(raw, &resp); e != nil {
		return nil, e
	}
	out := make([]SortTrack, 0, len(resp.Songs))
	for i, s := range resp.Songs {
		out = append(out, SortTrack{
			SongID:    s.ID.String(),
			AlbumID:   s.Al.ID.String(),
			CD:        s.CD,
			No:        s.No,
			OrigIndex: i,
		})
	}
	return out, nil
}

// SortByAlbum 按 (publishTime asc, cd asc, no asc) 重排歌单内歌曲，还原「按专辑时间线听一遍」。
//
// 排序规则（design D2/D3）：
//   - 主→次：publishTime 升序 → cd 升序（字符串转 int）→ no 升序。
//   - 破平：publishTime 相同按 album.id 数值升序（把同一专辑聚合）。
//   - 最终兜底：OrigIndex 升序（稳定排序，任何两首歌都有确定顺序）。
//   - 无专辑歌曲（AlbumID 为 ""/"0"）收集到末尾，彼此保持 OrigIndex 序。
//   - 有专辑但 publishTime 未知（==0，album get 失败）排在已知之后、无专辑之前，彼此保持 OrigIndex 序。
//
// 自检（design D4）：排序前后 SongID 集合必须完全相同（只改顺序不增删），否则返回 error。
func SortByAlbum(tracks []SortTrack) ([]SortTrack, error) {
	if len(tracks) == 0 {
		return tracks, nil
	}
	inSet := make(map[string]struct{}, len(tracks))
	for _, t := range tracks {
		inSet[t.SongID] = struct{}{}
	}

	// 分桶：known（有专辑 + 已知 publishTime）/ unknown（有专辑 + 未知 publishTime）/ noAlbum（无专辑）。
	var known, unknown, noAlbum []SortTrack
	for _, t := range tracks {
		switch {
		case isNoAlbum(t.AlbumID):
			noAlbum = append(noAlbum, t)
		case t.PublishTime > 0:
			known = append(known, t)
		default:
			unknown = append(unknown, t)
		}
	}

	// known：按 (publishTime, albumID数值, cd数值, no, origIndex) 稳定排序。
	sort.SliceStable(known, func(i, j int) bool {
		a, b := known[i], known[j]
		if a.PublishTime != b.PublishTime {
			return a.PublishTime < b.PublishTime
		}
		if ai, bj := albumIDNum(a.AlbumID), albumIDNum(b.AlbumID); ai != bj {
			return ai < bj
		}
		if ca, cb := cdNum(a.CD), cdNum(b.CD); ca != cb {
			return ca < cb
		}
		if a.No != b.No {
			return a.No < b.No
		}
		return a.OrigIndex < b.OrigIndex
	})
	// unknown / noAlbum 各自保持 OrigIndex 升序（彼此原相对序）。
	sort.SliceStable(unknown, func(i, j int) bool { return unknown[i].OrigIndex < unknown[j].OrigIndex })
	sort.SliceStable(noAlbum, func(i, j int) bool { return noAlbum[i].OrigIndex < noAlbum[j].OrigIndex })

	out := make([]SortTrack, 0, len(tracks))
	out = append(out, known...)
	out = append(out, unknown...)
	out = append(out, noAlbum...)

	// 自检：集合不变（只改顺序不增删）。
	if err := assertSameSet(tracks, out); err != nil {
		return nil, err
	}
	return out, nil
}

// assertSameSet 校验两组 SortTrack 的 SongID 集合完全相同（含重复 id 数量）。
func assertSameSet(a, b []SortTrack) error {
	if len(a) != len(b) {
		return fmt.Errorf("排序自检失败：数量变化 %d → %d", len(a), len(b))
	}
	count := make(map[string]int, len(a))
	for _, t := range a {
		count[t.SongID]++
	}
	for _, t := range b {
		count[t.SongID]--
		if count[t.SongID] < 0 {
			return fmt.Errorf("排序自检失败：song_id %s 未经排序即出现或数量不一致", t.SongID)
		}
	}
	for id, c := range count {
		if c != 0 {
			return fmt.Errorf("排序自检失败：song_id %s 集合不一致（差 %d）", id, c)
		}
	}
	return nil
}

// isNoAlbum 判断 album id 是否表示无专辑（空或 "0"）。
func isNoAlbum(albumID string) bool {
	return albumID == "" || albumID == "0"
}

// albumIDNum 把 album id 字符串转 int64 用于数值破平；非法返回 0。
func albumIDNum(s string) int64 {
	n, _ := strconv.ParseInt(s, 10, 64)
	return n
}

// cdNum 把碟号字符串（如 "1"、"01"）转 int；空/非法返回 0。
func cdNum(s string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}
