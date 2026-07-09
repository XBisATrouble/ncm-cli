package transform

import (
	"encoding/json"

	"ncm-cli/internal/output"
)

// PlaylistBrief 是歌单精简对象。
type PlaylistBrief struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	TrackCount int     `json:"track_count"`
	Creator    Creator `json:"creator"`
	IsOwn      bool    `json:"is_own"`
}

// playlistItem 是上游歌单元素（list/detail/recommend 共用）的原始结构。
type playlistItem struct {
	ID          json.Number `json:"id"`
	Name        string      `json:"name"`
	TrackCount  int         `json:"trackCount"`
	Creator     struct {
		UserID   json.Number `json:"userId"`
		Nickname string      `json:"nickname"`
	} `json:"creator"`
	SpecialType int `json:"specialType"`
}

func (p playlistItem) toBrief(currentUID string) PlaylistBrief {
	return PlaylistBrief{
		ID:         p.ID.String(),
		Name:       p.Name,
		TrackCount: p.TrackCount,
		Creator:    Creator{ID: p.Creator.UserID.String(), Name: p.Creator.Nickname},
		IsOwn:      p.Creator.UserID.String() == currentUID || p.SpecialType == 5,
	}
}

// PlaylistsFromUser 解析 /user/playlist 的 playlist[] 为歌单精简数组，并保留上游顶层
// more 布尔作为分页信号。more 缺失时回退 false：/user/playlist 是 limit+1 模式，returned==limit
// 恒真不可用（design D3），故保守返回无下一页。
func PlaylistsFromUser(raw json.RawMessage, currentUID string) ([]PlaylistBrief, bool, *output.Error) {
	var resp struct {
		Playlist []playlistItem `json:"playlist"`
		More     *bool         `json:"more"`
	}
	if e := Decode(raw, &resp); e != nil {
		return nil, false, e
	}
	out := make([]PlaylistBrief, 0, len(resp.Playlist))
	for _, p := range resp.Playlist {
		out = append(out, p.toBrief(currentUID))
	}
	hasMore := false
	if resp.More != nil {
		hasMore = *resp.More
	}
	return out, hasMore, nil
}

// PlaylistFromDetail 解析 /playlist/detail 的 playlist 为歌单精简对象。
func PlaylistFromDetail(raw json.RawMessage, currentUID string) (PlaylistBrief, *output.Error) {
	var resp struct {
		Playlist playlistItem `json:"playlist"`
	}
	if e := Decode(raw, &resp); e != nil {
		return PlaylistBrief{}, e
	}
	if resp.Playlist.ID == "" {
		return PlaylistBrief{}, output.NewError(output.CodeNotFound, "歌单不存在")
	}
	return resp.Playlist.toBrief(currentUID), nil
}

// PlaylistsFromRecommend 解析 /recommend/resource 的 recommend[] 为歌单精简数组。
func PlaylistsFromRecommend(raw json.RawMessage, currentUID string) ([]PlaylistBrief, *output.Error) {
	var resp struct {
		Recommend []playlistItem `json:"recommend"`
	}
	if e := Decode(raw, &resp); e != nil {
		return nil, e
	}
	out := make([]PlaylistBrief, 0, len(resp.Recommend))
	for _, p := range resp.Recommend {
		out = append(out, p.toBrief(currentUID))
	}
	return out, nil
}

// TracksFromPlaylist 解析 /playlist/track/all 的 songs[] 为标准 song 数组。
func TracksFromPlaylist(raw json.RawMessage) ([]Song, *output.Error) {
	var resp struct {
		Songs []rawSong `json:"songs"`
	}
	if e := Decode(raw, &resp); e != nil {
		return nil, e
	}
	out := make([]Song, 0, len(resp.Songs))
	for _, s := range resp.Songs {
		out = append(out, s.toSong())
	}
	return out, nil
}
