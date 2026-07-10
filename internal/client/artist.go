package client

import (
	"encoding/json"
	"net/url"

	"ncm-cli/internal/output"
)

// ArtistDetail 调用 /artist/detail?id=
func ArtistDetail(id string) (json.RawMessage, *output.Error) {
	q := url.Values{}
	q.Set("id", id)
	return Get("/artist/detail", q)
}

// ArtistTopSong 调用 /artist/top/song?id=
func ArtistTopSong(id string) (json.RawMessage, *output.Error) {
	q := url.Values{}
	q.Set("id", id)
	return Get("/artist/top/song", q)
}

// ArtistSongs 调用 /artist/songs?id=&limit=&offset=
func ArtistSongs(id string, limit, offset int) (json.RawMessage, *output.Error) {
	q := url.Values{}
	q.Set("id", id)
	setPage(q, limit, offset)
	return Get("/artist/songs", q)
}

// ArtistAlbum 调用 /artist/album?id=&limit=&offset=
func ArtistAlbum(id string, limit, offset int) (json.RawMessage, *output.Error) {
	q := url.Values{}
	q.Set("id", id)
	setPage(q, limit, offset)
	return Get("/artist/album", q)
}

// SimiArtist 调用 /simi/artist?id=（相似歌手，需登录）。返回旧版歌手结构，含 alg 算法标记。
func SimiArtist(id string) (json.RawMessage, *output.Error) {
	q := url.Values{}
	q.Set("id", id)
	return Get("/simi/artist", q)
}
