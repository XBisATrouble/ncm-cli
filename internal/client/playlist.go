package client

import (
	"encoding/json"
	"net/url"
	"strconv"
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

// PlaylistReorderSongs 调用 /song/order/update 重排歌单内歌曲顺序。
// songIDs 为按新顺序排列的 song_id 列表。ids 必须以 JSON 数组形式提交（数值），
// 逗号分隔字符串会被 netease 拒为「传入的歌曲ID错误」（与 /playlist/order/update 同一陷阱）。
func PlaylistReorderSongs(pid string, songIDs []string) (json.RawMessage, *output.Error) {
	nums := make([]int64, 0, len(songIDs))
	for _, s := range songIDs {
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return nil, output.NewError(output.CodeInvalidArgument, "歌曲 id 非法: "+s)
		}
		nums = append(nums, n)
	}
	arr, _ := json.Marshal(nums)
	form := url.Values{}
	form.Set("pid", pid)
	form.Set("ids", string(arr))
	setNoCache(form)
	raw, e := Post("/song/order/update", form)
	if e != nil {
		return nil, e
	}
	if e := ensureOK(raw); e != nil {
		return nil, e
	}
	return raw, nil
}

// PlaylistOrder 调用 /playlist/order/update 调整用户歌单间顺序。
// ids 须以 JSON 数组形式提交（逗号分隔会被 netease 拒为「请求参数错误」），且需为数值（实测字符串数组不适用）。
func PlaylistOrder(ids []string) (json.RawMessage, *output.Error) {
	nums := make([]int64, 0, len(ids))
	for _, s := range ids {
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return nil, output.NewError(output.CodeInvalidArgument, "歌单 id 非法: "+s)
		}
		nums = append(nums, n)
	}
	arr, _ := json.Marshal(nums)
	form := url.Values{}
	form.Set("ids", string(arr))
	setNoCache(form)
	raw, e := Post("/playlist/order/update", form)
	if e != nil {
		return nil, e
	}
	if e := ensureOK(raw); e != nil {
		return nil, e
	}
	return raw, nil
}

// PlaylistRename 调用 /playlist/name/update 改歌单名。
func PlaylistRename(id, name string) (json.RawMessage, *output.Error) {
	form := url.Values{}
	form.Set("id", id)
	form.Set("name", name)
	setNoCache(form)
	raw, e := Post("/playlist/name/update", form)
	if e != nil {
		return nil, e
	}
	if e := ensureOK(raw); e != nil {
		return nil, e
	}
	return raw, nil
}

// PlaylistSetDesc 调用 /playlist/desc/update 改歌单描述。
func PlaylistSetDesc(id, desc string) (json.RawMessage, *output.Error) {
	form := url.Values{}
	form.Set("id", id)
	form.Set("desc", desc)
	setNoCache(form)
	raw, e := Post("/playlist/desc/update", form)
	if e != nil {
		return nil, e
	}
	if e := ensureOK(raw); e != nil {
		return nil, e
	}
	return raw, nil
}

// PlaylistSetTags 调用 /playlist/tags/update 改歌单标签。tags 逗号分隔。
func PlaylistSetTags(id string, tags []string) (json.RawMessage, *output.Error) {
	form := url.Values{}
	form.Set("id", id)
	form.Set("tags", strings.Join(tags, ","))
	setNoCache(form)
	raw, e := Post("/playlist/tags/update", form)
	if e != nil {
		return nil, e
	}
	if e := ensureOK(raw); e != nil {
		return nil, e
	}
	return raw, nil
}
