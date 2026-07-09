package client

import (
	"encoding/json"
	"net/url"
	"strings"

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

// PlaylistCreate 调用 /playlist/create 新建歌单。成功返回含新歌单 id 的响应（顶层 id 与 playlist.id 均有）。
func PlaylistCreate(name string) (json.RawMessage, *output.Error) {
	form := url.Values{}
	form.Set("name", name)
	setNoCache(form)
	raw, e := Post("/playlist/create", form)
	if e != nil {
		return nil, e
	}
	if e := ensureOK(raw); e != nil {
		return nil, e
	}
	return raw, nil
}

// PlaylistDelete 调用 /playlist/delete 删除歌单（ids 支持多个，逗号分隔）。
func PlaylistDelete(ids []string) (json.RawMessage, *output.Error) {
	form := url.Values{}
	form.Set("id", strings.Join(ids, ","))
	setNoCache(form)
	raw, e := Post("/playlist/delete", form)
	if e != nil {
		return nil, e
	}
	if e := ensureOK(raw); e != nil {
		return nil, e
	}
	return raw, nil
}

// PlaylistTracks 调用 /playlist/tracks 向歌单添加/移除歌曲。op 取 "add" 或 "del"。
// 该端点响应被包裹为 {"status":200,"body":{"code":N}}，由 ensureTracksOK 校验。
func PlaylistTracks(op, pid string, songIDs []string) (json.RawMessage, *output.Error) {
	form := url.Values{}
	form.Set("op", op)
	form.Set("pid", pid)
	form.Set("tracks", strings.Join(songIDs, ","))
	setNoCache(form)
	raw, e := Post("/playlist/tracks", form)
	if e != nil {
		return nil, e
	}
	if e := ensureTracksOK(raw); e != nil {
		return nil, e
	}
	return raw, nil
}
