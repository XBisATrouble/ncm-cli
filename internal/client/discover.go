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

// Dislike 将指定歌曲从当前每日推荐标记为不喜欢。调用 /recommend/songs/dislike?id=（写，需登录）。
// 必须带 timestamp 防上游缓存。成功返回 {data: 替补进来的新歌（旧版结构，含 position）}；
// id 不在今日日推池时上游返回 HTTP/业务码 432（已由 parseResp 识别为 NO_MORE_RECOMMENDATION）。
// 成功响应顶层无 code 字段（直接 {data:{...}}），故不走 ensureOK，HTTP 200 即成功。
func Dislike(id string) (json.RawMessage, *output.Error) {
	form := url.Values{}
	form.Set("id", id)
	setNoCache(form)
	return Post("/recommend/songs/dislike", form)
}

// FmTrash 将指定歌曲移入私人 FM 垃圾桶。调用 /fm_trash?id=（写，需登录）。
// 必须带 timestamp 防上游缓存。不校验 id 是否在当前 FM 流，任意 id 均返回 200；
// 成功返回 {songs,count,code}，写成功以自身响应为准（陷阱⑩：写后勿即时读验证）。
func FmTrash(id string) (json.RawMessage, *output.Error) {
	form := url.Values{}
	form.Set("id", id)
	setNoCache(form)
	raw, e := Post("/fm_trash", form)
	if e != nil {
		return nil, e
	}
	if e := ensureOK(raw); e != nil {
		return nil, e
	}
	return raw, nil
}
