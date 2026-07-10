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

// DislikeReplacement 是日推 dislike 成功后替补进来的新歌（旧版结构）+ 被替换位置。
type DislikeReplacement struct {
	Song
	Position int `json:"position"`
}

// dislikeDataItem 是 dislike 替补歌的旧版结构（artists/album/duration/alias）+ position。
type dislikeDataItem struct {
	similarSongItem
	Position int `json:"position"`
}

// DislikeReplacementFromResp 解析 /recommend/songs/dislike 成功响应的 data（替补歌，旧版结构）。
// data 含 position（被替换位置）；432（不在今日池）已在 client 层拦截为 NO_MORE_RECOMMENDATION。
func DislikeReplacementFromResp(raw json.RawMessage) (DislikeReplacement, *output.Error) {
	var resp struct {
		Data dislikeDataItem `json:"data"`
	}
	if e := Decode(raw, &resp); e != nil {
		return DislikeReplacement{}, e
	}
	return DislikeReplacement{Song: resp.Data.toSong(), Position: resp.Data.Position}, nil
}

// FmTrashResult 是 FM 垃圾桶写结果精简对象。id 由调用方传入（响应不含传入 id）。
type FmTrashResult struct {
	ID    string `json:"id"`
	Songs []Song `json:"songs"`
	Count int    `json:"count"`
}

// FmTrashFromResp 解析 /fm_trash 的 {songs,count}。songs 为旧版结构（实测多为 []）。
func FmTrashFromResp(raw json.RawMessage, id string) (FmTrashResult, *output.Error) {
	var resp struct {
		Songs []similarSongItem `json:"songs"`
		Count int               `json:"count"`
	}
	if e := Decode(raw, &resp); e != nil {
		return FmTrashResult{}, e
	}
	out := FmTrashResult{ID: id, Count: resp.Count, Songs: make([]Song, 0, len(resp.Songs))}
	for _, s := range resp.Songs {
		out.Songs = append(out.Songs, s.toSong())
	}
	return out, nil
}
