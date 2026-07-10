package transform

import (
	"encoding/json"

	"ncm-cli/internal/output"
)

// AccountStatus 是登录状态精简对象。
type AccountStatus struct {
	UserID   string `json:"user_id"`
	Nickname string `json:"nickname"`
}

// AccountStatusFromLogin 解析 /login/status；profile 为空返回 NOT_LOGGED_IN。
func AccountStatusFromLogin(raw json.RawMessage) (AccountStatus, *output.Error) {
	var resp struct {
		Data struct {
			Profile *struct {
				UserID   json.Number `json:"userId"`
				Nickname string      `json:"nickname"`
			} `json:"profile"`
		} `json:"data"`
	}
	if e := Decode(raw, &resp); e != nil {
		return AccountStatus{}, e
	}
	if resp.Data.Profile == nil {
		return AccountStatus{}, output.NewErrorWithHint(output.CodeNotLoggedIn,
			"未登录",
			"上游服务端需保持登录态，联系服务端重新登录后重试")
	}
	return AccountStatus{
		UserID:   resp.Data.Profile.UserID.String(),
		Nickname: resp.Data.Profile.Nickname,
	}, nil
}

// AccountDetailInfo 是账号详情精简对象。
type AccountDetailInfo struct {
	UserID        string `json:"user_id"`
	Nickname      string `json:"nickname"`
	VipType       int    `json:"vip_type"`
	Level         int    `json:"level"`
	PlaylistCount int    `json:"playlist_count"`
	Follows       int    `json:"follows"`
	Followeds     int    `json:"followeds"`
}

// AccountDetailFromUser 解析 /user/detail 的 { level, profile } 为账号详情对象。
func AccountDetailFromUser(raw json.RawMessage) (AccountDetailInfo, *output.Error) {
	var resp struct {
		Level   int `json:"level"`
		Profile struct {
			UserID        json.Number `json:"userId"`
			Nickname      string      `json:"nickname"`
			VipType       int         `json:"vipType"`
			PlaylistCount int         `json:"playlistCount"`
			Follows       int         `json:"follows"`
			Followeds     int         `json:"followeds"`
		} `json:"profile"`
	}
	if e := Decode(raw, &resp); e != nil {
		return AccountDetailInfo{}, e
	}
	if resp.Profile.UserID == "" {
		return AccountDetailInfo{}, output.NewErrorWithHint(output.CodeNotLoggedIn,
			"未登录",
			"上游服务端需保持登录态，联系服务端重新登录后重试")
	}
	return AccountDetailInfo{
		UserID:        resp.Profile.UserID.String(),
		Nickname:      resp.Profile.Nickname,
		VipType:       resp.Profile.VipType,
		Level:         resp.Level,
		PlaylistCount: resp.Profile.PlaylistCount,
		Follows:       resp.Profile.Follows,
		Followeds:     resp.Profile.Followeds,
	}, nil
}

// RecentSong 是最近播放精简对象（标准 song + 播放时刻）。
type RecentSong struct {
	Song
	PlayedAt int64 `json:"played_at"` // 上游 playTime，绝对毫秒时间戳
}

// RecentSongsFromResp 解析 /record/recent/song 的 data.list[]。
// 歌曲对象在 item.data（非 item.song，新版结构 ar/al/dt），外层 playTime（绝对毫秒）归一为 played_at。id 转 string。
func RecentSongsFromResp(raw json.RawMessage) ([]RecentSong, *output.Error) {
	var resp struct {
		Data struct {
			List []struct {
				PlayTime int64   `json:"playTime"`
				Song     rawSong `json:"data"`
			} `json:"list"`
		} `json:"data"`
	}
	if e := Decode(raw, &resp); e != nil {
		return nil, e
	}
	out := make([]RecentSong, 0, len(resp.Data.List))
	for _, it := range resp.Data.List {
		out = append(out, RecentSong{Song: it.Song.toSong(), PlayedAt: it.PlayTime})
	}
	return out, nil
}

// RecordItem 是播放排行精简对象。
type RecordItem struct {
	PlayCount int  `json:"play_count"`
	Score     int  `json:"score"`
	Song      Song `json:"song"`
}

type recordEntry struct {
	PlayCount int     `json:"playCount"`
	Score     int     `json:"score"`
	Song      rawSong `json:"song"`
}

// UserRecordFromResp 解析 /user/record 的 weekData/allData（顶层无 data 包裹）。
// 上游按 type 只返回其中一个数组，此处取实际非空的那个归一为 {play_count, score, song}，song 用新版适配器。
func UserRecordFromResp(raw json.RawMessage) ([]RecordItem, *output.Error) {
	var resp struct {
		WeekData []recordEntry `json:"weekData"`
		AllData  []recordEntry `json:"allData"`
	}
	if e := Decode(raw, &resp); e != nil {
		return nil, e
	}
	entries := resp.WeekData
	if entries == nil {
		entries = resp.AllData
	}
	out := make([]RecordItem, 0, len(entries))
	for _, e := range entries {
		out = append(out, RecordItem{PlayCount: e.PlayCount, Score: e.Score, Song: e.Song.toSong()})
	}
	return out, nil
}

// SubAlbum 是收藏专辑精简对象。
type SubAlbum struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Artists    []Artist `json:"artists"`
	TrackCount int      `json:"track_count"` // 上游 size
	SubTime    int64    `json:"sub_time"`    // 上游 subTime，绝对毫秒
}

// SubAlbumsFromResp 解析 /album/sublist 的 {count,hasMore,data[]}。
// artists 是冗余旧版歌手对象（含 img1v1/picId），此处只取 id+name 瘦身。返回 (albums, count, hasMore)。
func SubAlbumsFromResp(raw json.RawMessage) ([]SubAlbum, int, bool, *output.Error) {
	var resp struct {
		Count   int  `json:"count"`
		HasMore bool `json:"hasMore"`
		Data    []struct {
			ID      json.Number `json:"id"`
			Name    string      `json:"name"`
			Artists []rawArtist `json:"artists"`
			Size    int         `json:"size"`
			SubTime int64       `json:"subTime"`
		} `json:"data"`
	}
	if e := Decode(raw, &resp); e != nil {
		return nil, 0, false, e
	}
	out := make([]SubAlbum, 0, len(resp.Data))
	for _, a := range resp.Data {
		out = append(out, SubAlbum{
			ID:         a.ID.String(),
			Name:       a.Name,
			Artists:    artistsTo(a.Artists),
			TrackCount: a.Size,
			SubTime:    a.SubTime,
		})
	}
	return out, resp.Count, resp.HasMore, nil
}

// SubArtist 是收藏歌手精简对象。
type SubArtist struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	MusicSize int    `json:"music_size"`
	AlbumSize int    `json:"album_size"`
}

// SubArtistsFromResp 解析 /artist/sublist 的 {count,hasMore,data[]}。
// 歌手对象为旧版结构（含 img1v1/picId 等冗余），此处瘦身；空账号 count=0 返回空数组。
func SubArtistsFromResp(raw json.RawMessage) ([]SubArtist, int, bool, *output.Error) {
	var resp struct {
		Count   int  `json:"count"`
		HasMore bool `json:"hasMore"`
		Data    []struct {
			ID        json.Number `json:"id"`
			Name      string      `json:"name"`
			MusicSize int         `json:"musicSize"`
			AlbumSize int         `json:"albumSize"`
		} `json:"data"`
	}
	if e := Decode(raw, &resp); e != nil {
		return nil, 0, false, e
	}
	out := make([]SubArtist, 0, len(resp.Data))
	for _, a := range resp.Data {
		out = append(out, SubArtist{
			ID:        a.ID.String(),
			Name:      a.Name,
			MusicSize: a.MusicSize,
			AlbumSize: a.AlbumSize,
		})
	}
	return out, resp.Count, resp.HasMore, nil
}
