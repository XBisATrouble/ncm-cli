package client

import (
	"encoding/json"
	"net/url"

	"ncm-cli/internal/output"
)

// LikeList 调用 /likelist?uid=（红心歌曲 id 列表，需登录）
func LikeList(uid string) (json.RawMessage, *output.Error) {
	q := url.Values{}
	q.Set("uid", uid)
	return Get("/likelist", q)
}
