package client

import (
	"encoding/json"
	"net/url"
	"strconv"

	"ncm-cli/internal/output"
)

// LoginStatus 调用 /login/status
func LoginStatus() (json.RawMessage, *output.Error) {
	return Get("/login/status", nil)
}

// UserAccount 调用 /user/account（当前登录账号）
func UserAccount() (json.RawMessage, *output.Error) {
	return Get("/user/account", nil)
}

// UserDetail 调用 /user/detail?uid=（账号详情，含 level/playlistCount/follows/followeds）
func UserDetail(uid string) (json.RawMessage, *output.Error) {
	q := url.Values{}
	q.Set("uid", uid)
	return Get("/user/detail", q)
}

// RecentSongs 调用 /record/recent/song?limit=（最近播放，需登录）。
// 实测上游 limit 疑似不生效（传 2 返回 300），分页靠调用方客户端截断，不依赖上游 limit。
func RecentSongs(limit int) (json.RawMessage, *output.Error) {
	q := url.Values{}
	setPage(q, limit, 0)
	return Get("/record/recent/song", q)
}

// UserRecord 调用 /user/record?uid=&type=（听歌排行，需登录）。
// recordType 1=周榜（weekData），0=总榜（allData）；uid 取自登录账号。
func UserRecord(uid string, recordType int) (json.RawMessage, *output.Error) {
	q := url.Values{}
	q.Set("uid", uid)
	q.Set("type", strconv.Itoa(recordType))
	return Get("/user/record", q)
}

// AlbumSublist 调用 /album/sublist?limit=&offset=（收藏专辑，需登录）。
func AlbumSublist(limit, offset int) (json.RawMessage, *output.Error) {
	q := url.Values{}
	setPage(q, limit, offset)
	return Get("/album/sublist", q)
}

// ArtistSublist 调用 /artist/sublist?limit=&offset=（收藏歌手，需登录）。
func ArtistSublist(limit, offset int) (json.RawMessage, *output.Error) {
	q := url.Values{}
	setPage(q, limit, offset)
	return Get("/artist/sublist", q)
}
