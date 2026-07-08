package client

import (
	"encoding/json"
	"net/url"

	"ncm-cli/internal/output"
)

// RecommendSongs 调用 /recommend/songs（每日推荐歌曲，需登录）
func RecommendSongs() (json.RawMessage, *output.Error) {
	return Get("/recommend/songs", nil)
}

// RecommendResource 调用 /recommend/resource（每日推荐歌单，需登录）
func RecommendResource() (json.RawMessage, *output.Error) {
	return Get("/recommend/resource", nil)
}

// PersonalFM 调用 /personal_fm（私人 FM，需登录）
func PersonalFM() (json.RawMessage, *output.Error) {
	return Get("/personal_fm", nil)
}

// PersonalizedNewsong 调用 /personalized/newsong?limit=
func PersonalizedNewsong(limit int) (json.RawMessage, *output.Error) {
	q := url.Values{}
	setPage(q, limit, 0)
	return Get("/personalized/newsong", q)
}

// Toplist 调用 /toplist（榜单列表）
func Toplist() (json.RawMessage, *output.Error) {
	return Get("/toplist", nil)
}
