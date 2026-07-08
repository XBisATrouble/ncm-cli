package client

import (
	"encoding/json"
	"net/url"

	"ncm-cli/internal/output"
)

// Album 调用 /album?id=
func Album(id string) (json.RawMessage, *output.Error) {
	q := url.Values{}
	q.Set("id", id)
	return Get("/album", q)
}

// AlbumNew 调用 /album/new?limit=&offset=
func AlbumNew(limit, offset int) (json.RawMessage, *output.Error) {
	q := url.Values{}
	setPage(q, limit, offset)
	return Get("/album/new", q)
}
