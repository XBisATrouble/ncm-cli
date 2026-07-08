package transform

import (
	"encoding/json"
	"time"

	"ncm-cli/internal/output"
)

// Song 是标准歌曲精简对象。
type Song struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Artists    []Artist `json:"artists"`
	Album      Album    `json:"album"`
	DurationMs int      `json:"duration_ms"`
	Fee        string   `json:"fee"`
	Alias      []string `json:"alias,omitempty"`
}

// SongURL 是播放地址精简对象，expire_at 为绝对 Unix 秒时间戳。
type SongURL struct {
	ID       string `json:"id"`
	URL      string `json:"url"`
	BR       int    `json:"br"`
	Size     int64  `json:"size"`
	ExpireAt int64  `json:"expire_at"`
}

// Lyric 是 LRC 歌词精简对象。
type Lyric struct {
	Lyric          string `json:"lyric"`
	HasTranslation bool   `json:"has_translation"`
	Translation    string `json:"translation,omitempty"`
}

// LyricWord 是逐字歌词精简对象。
type LyricWord struct {
	Yrc string `json:"yrc"`
}

// rawSong 是 /song/detail、search、artist songs、playlist tracks 等返回的标准歌曲原始结构。
type rawSong struct {
	ID   json.Number `json:"id"`
	Name string      `json:"name"`
	Ar   []rawArtist `json:"ar"`
	Al   rawAlbum    `json:"al"`
	Dt   int         `json:"dt"`
	Fee  int         `json:"fee"`
	Alia []string    `json:"alia"`
}

func (r rawSong) toSong() Song {
	return Song{
		ID:         r.ID.String(),
		Name:       r.Name,
		Artists:    artistsTo(r.Ar),
		Album:      albumTo(r.Al),
		DurationMs: r.Dt,
		Fee:        feeSemantic(r.Fee),
		Alias:      r.Alia,
	}
}

// similarSongItem 是旧版字段结构的歌曲元素（artists/album/duration），
// /simi/song、/personal_fm、/personalized/newsong 共用。
type similarSongItem struct {
	ID       json.Number `json:"id"`
	Name     string      `json:"name"`
	Artists  []rawArtist `json:"artists"`
	Album    rawAlbum    `json:"album"`
	Duration int         `json:"duration"`
	Fee      int         `json:"fee"`
	Alia     []string    `json:"alias"`
}

func (s similarSongItem) toSong() Song {
	return Song{
		ID:         s.ID.String(),
		Name:       s.Name,
		Artists:    artistsTo(s.Artists),
		Album:      albumTo(s.Album),
		DurationMs: s.Duration,
		Fee:        feeSemantic(s.Fee),
		Alias:      s.Alia,
	}
}

// SongsFromDetail 解析 /song/detail 的 { songs: [...] } 为标准 song 数组。
func SongsFromDetail(raw json.RawMessage) ([]Song, *output.Error) {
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

// SongsFromSimilar 解析 /simi/song 的旧版字段结构并归一为标准 song 数组。
func SongsFromSimilar(raw json.RawMessage) ([]Song, *output.Error) {
	var resp struct {
		Songs []similarSongItem `json:"songs"`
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

// SongsFromList 解析以 { songs: [...] } 为顶层的标准歌曲列表响应。
func SongsFromList(raw json.RawMessage) ([]Song, *output.Error) {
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

// SongURLsFromV1 解析 /song/url/v1 的 { data: [...] }，expi(相对秒)+now 换算为 expire_at。
func SongURLsFromV1(raw json.RawMessage) ([]SongURL, *output.Error) {
	var resp struct {
		Data []struct {
			ID   json.Number `json:"id"`
			URL  string      `json:"url"`
			BR   int         `json:"br"`
			Size int64       `json:"size"`
			Expi int64       `json:"expi"`
		} `json:"data"`
	}
	if e := Decode(raw, &resp); e != nil {
		return nil, e
	}
	now := time.Now().Unix()
	out := make([]SongURL, 0, len(resp.Data))
	for _, d := range resp.Data {
		out = append(out, SongURL{
			ID:       d.ID.String(),
			URL:      d.URL,
			BR:       d.BR,
			Size:     d.Size,
			ExpireAt: now + d.Expi,
		})
	}
	return out, nil
}

// LyricFromResp 解析 /lyric 的 lrc/tlyric 为精简歌词对象。
func LyricFromResp(raw json.RawMessage) (Lyric, *output.Error) {
	var resp struct {
		Lrc struct {
			Lyric string `json:"lyric"`
		} `json:"lrc"`
		Tlyric struct {
			Lyric string `json:"lyric"`
		} `json:"tlyric"`
	}
	if e := Decode(raw, &resp); e != nil {
		return Lyric{}, e
	}
	l := Lyric{Lyric: resp.Lrc.Lyric, HasTranslation: resp.Tlyric.Lyric != ""}
	if l.HasTranslation {
		l.Translation = resp.Tlyric.Lyric
	}
	return l, nil
}

// LyricWordFromResp 解析 /lyric/new 的 yrc 为逐字歌词对象；无 yrc 时返回空串。
func LyricWordFromResp(raw json.RawMessage) (LyricWord, *output.Error) {
	var resp struct {
		Yrc *struct {
			Lyric string `json:"lyric"`
		} `json:"yrc"`
	}
	if e := Decode(raw, &resp); e != nil {
		return LyricWord{}, e
	}
	if resp.Yrc != nil {
		return LyricWord{Yrc: resp.Yrc.Lyric}, nil
	}
	return LyricWord{Yrc: ""}, nil
}
