package transform

import (
	"encoding/json"

	"ncm-cli/internal/output"
)

// SongsFromDaily 解析 /recommend/songs 的 data.dailySongs[]（标准结构）。
func SongsFromDaily(raw json.RawMessage) ([]Song, *output.Error) {
	var resp struct {
		Data struct {
			DailySongs []rawSong `json:"dailySongs"`
		} `json:"data"`
	}
	if e := Decode(raw, &resp); e != nil {
		return nil, e
	}
	out := make([]Song, 0, len(resp.Data.DailySongs))
	for _, s := range resp.Data.DailySongs {
		out = append(out, s.toSong())
	}
	return out, nil
}

// SongsFromFM 解析 /personal_fm 的 data[]（旧版结构）。
func SongsFromFM(raw json.RawMessage) ([]Song, *output.Error) {
	var resp struct {
		Data []similarSongItem `json:"data"`
	}
	if e := Decode(raw, &resp); e != nil {
		return nil, e
	}
	out := make([]Song, 0, len(resp.Data))
	for _, s := range resp.Data {
		out = append(out, s.toSong())
	}
	return out, nil
}

// SongsFromNewsong 解析 /personalized/newsong 的 result[].song（旧版结构）。
func SongsFromNewsong(raw json.RawMessage) ([]Song, *output.Error) {
	var resp struct {
		Result []struct {
			Song similarSongItem `json:"song"`
		} `json:"result"`
	}
	if e := Decode(raw, &resp); e != nil {
		return nil, e
	}
	out := make([]Song, 0, len(resp.Result))
	for _, r := range resp.Result {
		out = append(out, r.Song.toSong())
	}
	return out, nil
}

// Toplist 是榜单精简对象。
type Toplist struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	UpdateFrequency string `json:"update_frequency"`
}

// ToplistsFromList 解析 /toplist 的 list[] 为榜单数组。
func ToplistsFromList(raw json.RawMessage) ([]Toplist, *output.Error) {
	var resp struct {
		List []struct {
			ID              json.Number `json:"id"`
			Name            string      `json:"name"`
			UpdateFrequency string      `json:"updateFrequency"`
		} `json:"list"`
	}
	if e := Decode(raw, &resp); e != nil {
		return nil, e
	}
	out := make([]Toplist, 0, len(resp.List))
	for _, t := range resp.List {
		out = append(out, Toplist{
			ID:              t.ID.String(),
			Name:            t.Name,
			UpdateFrequency: t.UpdateFrequency,
		})
	}
	return out, nil
}
