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

// Like 将歌曲加入红心。调用 /like?like=true（实测加入红心歌单生效）。
// 响应 {"code":200,"songs":[],"playlistId":<红心歌单id>}。必须带 timestamp 防上游缓存。
func Like(id string) (json.RawMessage, *output.Error) {
	form := url.Values{}
	form.Set("id", id)
	form.Set("like", "true")
	setNoCache(form)
	raw, e := Post("/like", form)
	if e != nil {
		return nil, e
	}
	if e := ensureOK(raw); e != nil {
		return nil, e
	}
	return raw, nil
}

// Unlike 将歌曲移出红心。实测 /like?like=false 在本上游对「移出红心歌单」不生效（返回 200 但歌曲仍在），
// 故改用 /playlist/tracks op=del 移出红心歌单（specialType==5）。uid 用于定位当前用户的红心歌单。
func Unlike(id, uid string) (json.RawMessage, *output.Error) {
	pid, e := likePlaylistID(uid)
	if e != nil {
		return nil, e
	}
	return PlaylistTracks("del", pid, []string{id})
}

// likePlaylistID 查找当前用户的红心歌单 id（/user/playlist 中 specialType==5 的歌单）。
func likePlaylistID(uid string) (string, *output.Error) {
	raw, e := UserPlaylist(uid, 200, 0)
	if e != nil {
		return "", e
	}
	var resp struct {
		Playlist []struct {
			ID          json.Number `json:"id"`
			SpecialType int         `json:"specialType"`
		} `json:"playlist"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return "", output.NewError(output.CodeUpstreamError, "解析红心歌单列表失败: "+err.Error())
	}
	for _, p := range resp.Playlist {
		if p.SpecialType == 5 {
			return p.ID.String(), nil
		}
	}
	return "", output.NewErrorWithHint(output.CodeNotFound, "未找到红心歌单",
		"红心歌单由 specialType==5 识别，确认账号已生成「我喜欢的音乐」歌单")
}
