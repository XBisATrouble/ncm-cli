package client

import (
	"encoding/json"
	"net/url"
	"strings"

	"ncm-cli/internal/output"
)

// SongDetail 调用 /song/detail?ids=
func SongDetail(ids []string) (json.RawMessage, *output.Error) {
	q := url.Values{}
	q.Set("ids", strings.Join(ids, ","))
	return Get("/song/detail", q)
}

// SongURLV1 调用 /song/url/v1?id=&level=standard
func SongURLV1(ids []string) (json.RawMessage, *output.Error) {
	q := url.Values{}
	q.Set("id", strings.Join(ids, ","))
	q.Set("level", "standard")
	return Get("/song/url/v1", q)
}

// Lyric 调用 /lyric?id=
func Lyric(id string) (json.RawMessage, *output.Error) {
	q := url.Values{}
	q.Set("id", id)
	return Get("/lyric", q)
}

// LyricNew 调用 /lyric/new?id=
func LyricNew(id string) (json.RawMessage, *output.Error) {
	q := url.Values{}
	q.Set("id", id)
	return Get("/lyric/new", q)
}

// SimilarSong 调用 /simi/song?id=
func SimilarSong(id string) (json.RawMessage, *output.Error) {
	q := url.Values{}
	q.Set("id", id)
	return Get("/simi/song", q)
}
