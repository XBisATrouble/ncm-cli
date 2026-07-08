package transform

import (
	"encoding/json"

	"ncm-cli/internal/output"
)

// ArtistDetail 是歌手精简对象。
type ArtistDetail struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Alias      []string `json:"alias"`
	AlbumCount int      `json:"album_count"`
	MvCount    int      `json:"mv_count"`
}

// ArtistFromDetail 解析 /artist/detail 的 data.artist 为歌手精简对象。
func ArtistFromDetail(raw json.RawMessage) (ArtistDetail, *output.Error) {
	var resp struct {
		Data struct {
			Artist struct {
				ID        json.Number `json:"id"`
				Name      string      `json:"name"`
				Alias     []string    `json:"alias"`
				AlbumSize int         `json:"albumSize"`
				MusicSize int         `json:"musicSize"`
				MvSize    int         `json:"mvSize"`
			} `json:"artist"`
		} `json:"data"`
	}
	if e := Decode(raw, &resp); e != nil {
		return ArtistDetail{}, e
	}
	a := resp.Data.Artist
	// 上游对不存在的歌手：长 id 返回 code 404 + artist null（解析后 id 为空）；
	// 短 id 返回 code 200 + 占位 artist（id=查询值、name 含 unknown、计数全 0）。
	if a.ID == "" || (a.AlbumSize == 0 && a.MusicSize == 0 && a.MvSize == 0) {
		return ArtistDetail{}, output.NewError(output.CodeNotFound, "歌手不存在")
	}
	if a.Alias == nil {
		a.Alias = []string{}
	}
	return ArtistDetail{
		ID:         a.ID.String(),
		Name:       a.Name,
		Alias:      a.Alias,
		AlbumCount: a.AlbumSize,
		MvCount:    a.MvSize,
	}, nil
}
