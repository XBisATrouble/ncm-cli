package client

import (
	"encoding/json"
	"net/url"

	"ncm-cli/internal/output"
)

// UserPlaylist 调用 /user/playlist?uid=&limit=&offset=
func UserPlaylist(uid string, limit, offset int) (json.RawMessage, *output.Error) {
	q := url.Values{}
	q.Set("uid", uid)
	setPage(q, limit, offset)
	return Get("/user/playlist", q)
}

// PlaylistDetail 调用 /playlist/detail?id=
func PlaylistDetail(id string) (json.RawMessage, *output.Error) {
	q := url.Values{}
	q.Set("id", id)
	return Get("/playlist/detail", q)
}

// PlaylistTrackAll 调用 /playlist/track/all?id=&limit=&offset=
func PlaylistTrackAll(id string, limit, offset int) (json.RawMessage, *output.Error) {
	q := url.Values{}
	q.Set("id", id)
	setPage(q, limit, offset)
	return Get("/playlist/track/all", q)
}
