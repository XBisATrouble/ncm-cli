package transform

import (
	"encoding/json"

	"ncm-cli/internal/output"
)

// AlbumBrief 是专辑精简对象（列表形态）。
type AlbumBrief struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Artist      Artist `json:"artist"`
	PublishTime int64  `json:"publish_time"`
}

// AlbumDetail 是专辑详情精简对象，在 AlbumBrief 基础上增加曲目数与曲目列表。
type AlbumDetail struct {
	AlbumBrief
	TrackCount int    `json:"track_count"`
	Tracks     []Song `json:"tracks"`
}

// rawAlbumItem 是上游专辑元素（hotAlbums/albums）的原始结构，含单个 artist 引用。
type rawAlbumItem struct {
	ID          json.Number `json:"id"`
	Name        string      `json:"name"`
	Artist      rawArtist   `json:"artist"`
	PublishTime int64       `json:"publishTime"`
}

func (a rawAlbumItem) toBrief() AlbumBrief {
	return AlbumBrief{
		ID:          a.ID.String(),
		Name:        a.Name,
		Artist:      Artist{ID: a.Artist.ID.String(), Name: a.Artist.Name},
		PublishTime: a.PublishTime,
	}
}

// AlbumFromDetail 解析 /album 的 { album, songs } 为专辑详情对象。
func AlbumFromDetail(raw json.RawMessage) (AlbumDetail, *output.Error) {
	var resp struct {
		Album struct {
			ID          json.Number `json:"id"`
			Name        string      `json:"name"`
			Artist      rawArtist   `json:"artist"`
			Size        int         `json:"size"`
			PublishTime int64       `json:"publishTime"`
		} `json:"album"`
		Songs []rawSong `json:"songs"`
	}
	if e := Decode(raw, &resp); e != nil {
		return AlbumDetail{}, e
	}
	if resp.Album.ID == "" {
		return AlbumDetail{}, output.NewError(output.CodeNotFound, "专辑不存在")
	}
	tracks := make([]Song, 0, len(resp.Songs))
	for _, s := range resp.Songs {
		tracks = append(tracks, s.toSong())
	}
	return AlbumDetail{
		AlbumBrief: AlbumBrief{
			ID:          resp.Album.ID.String(),
			Name:        resp.Album.Name,
			Artist:      Artist{ID: resp.Album.Artist.ID.String(), Name: resp.Album.Artist.Name},
			PublishTime: resp.Album.PublishTime,
		},
		TrackCount: resp.Album.Size,
		Tracks:     tracks,
	}, nil
}

// AlbumsFromArtist 解析 /artist/album 的 hotAlbums[] 为专辑精简数组。
func AlbumsFromArtist(raw json.RawMessage) ([]AlbumBrief, *output.Error) {
	var resp struct {
		HotAlbums []rawAlbumItem `json:"hotAlbums"`
	}
	if e := Decode(raw, &resp); e != nil {
		return nil, e
	}
	out := make([]AlbumBrief, 0, len(resp.HotAlbums))
	for _, a := range resp.HotAlbums {
		out = append(out, a.toBrief())
	}
	return out, nil
}

// AlbumsFromNew 解析 /album/new 的 albums[] 为专辑精简数组。
func AlbumsFromNew(raw json.RawMessage) ([]AlbumBrief, *output.Error) {
	var resp struct {
		Albums []rawAlbumItem `json:"albums"`
	}
	if e := Decode(raw, &resp); e != nil {
		return nil, e
	}
	out := make([]AlbumBrief, 0, len(resp.Albums))
	for _, a := range resp.Albums {
		out = append(out, a.toBrief())
	}
	return out, nil
}
