package cmd

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/spf13/cobra"

	"ncm-cli/internal/client"
	"ncm-cli/internal/output"
	"ncm-cli/internal/transform"
)

var (
	playlistID     string
	playlistUID    string
	playlistLimit  int
	playlistOffset int
	// 写命令专用 flag
	playlistName      string // create / rename --name
	playlistDeleteID  string // delete --id（逗号分隔多 id）
	playlistPID       string // add/remove-song --id（--pid 为等价 alias，绑同一变量）
	playlistSongIDs   string // add/remove-song --song-ids（逗号分隔）
	playlistNoReverse bool   // add-song --no-reverse（跳过默认反转）
	playlistBy        string // reorder-songs --by
	playlistOrderStr  string // reorder --order（逗号分隔歌单 id）
	playlistDesc      string // set-desc --desc
	playlistTags      string // set-tags --tags（逗号分隔）
)

var playlistCmd = &cobra.Command{
	Use:   "playlist",
	Short: "歌单查询与写操作",
}

var playlistListCmd = &cobra.Command{
	Use:   "list",
	Short: "查询用户歌单列表",
	RunE: func(cmd *cobra.Command, args []string) error {
		if playlistUID == "" {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --uid"))
		}
		raw, e := client.UserPlaylist(playlistUID, playlistLimit, playlistOffset)
		if e != nil {
			output.Fail(e)
		}
		if Raw() {
			output.RenderRaw(raw)
			return nil
		}
		list, hasMore, e2 := transform.PlaylistsFromUser(raw, currentUID())
		if e2 != nil {
			output.Fail(e2)
		}
		output.Render(map[string]any{
			"playlists": list,
			"page":      output.BuildPage(playlistLimit, playlistOffset, len(list), nil, hasMore),
		})
		return nil
	},
}

var playlistGetCmd = &cobra.Command{
	Use:   "get",
	Short: "查询歌单详情",
	RunE: func(cmd *cobra.Command, args []string) error {
		if playlistID == "" {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --id"))
		}
		raw, e := client.PlaylistDetail(playlistID)
		if e != nil {
			output.Fail(e)
		}
		if Raw() {
			output.RenderRaw(raw)
			return nil
		}
		p, e2 := transform.PlaylistFromDetail(raw, currentUID())
		if e2 != nil {
			output.Fail(e2)
		}
		output.Render(p)
		return nil
	},
}

var playlistTracksCmd = &cobra.Command{
	Use:   "tracks",
	Short: "查询歌单全部歌曲",
	RunE: func(cmd *cobra.Command, args []string) error {
		if playlistID == "" {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --id"))
		}
		raw, e := client.PlaylistTrackAll(playlistID, playlistLimit, playlistOffset)
		if e != nil {
			output.Fail(e)
		}
		if Raw() {
			output.RenderRaw(raw)
			return nil
		}
		songs, e2 := transform.TracksFromPlaylist(raw)
		if e2 != nil {
			output.Fail(e2)
		}
		hasMore := len(songs) == playlistLimit // 满页则可能还有（整数倍边界末页误报可接受，下游取空数组即停）
		output.Render(map[string]any{
			"tracks": songs,
			"page":   output.BuildPage(playlistLimit, playlistOffset, len(songs), nil, hasMore),
		})
		return nil
	},
}

var playlistCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "新建歌单（写操作）",
	RunE: func(cmd *cobra.Command, args []string) error {
		if playlistName == "" {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --name"))
		}
		dryRun, e := guardWrite(cmd)
		if e != nil {
			output.Fail(e)
		}
		if dryRun {
			renderMutation(true, map[string]any{"name": playlistName})
			return nil
		}
		raw, e := client.PlaylistCreate(playlistName)
		if e != nil {
			output.Fail(e)
		}
		// TODO(apply): 返回体新歌单 id 字段名待实测核对（design D5）。先尽力解析常见 id 字段。
		id := newPlaylistIDFromRaw(raw)
		renderMutation(false, map[string]any{"id": id, "name": playlistName})
		return nil
	},
}

var playlistDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "删除歌单（写操作，不可逆）",
	RunE: func(cmd *cobra.Command, args []string) error {
		if playlistDeleteID == "" {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --id"))
		}
		ids := splitComma(playlistDeleteID)
		if len(ids) == 0 {
			output.Fail(output.NewError(output.CodeInvalidArgument, "--id 无有效 id"))
		}
		dryRun, e := guardWrite(cmd)
		if e != nil {
			output.Fail(e)
		}
		if dryRun {
			renderMutation(true, map[string]any{
				"deleted_ids": ids,
				"hint":        "删除歌单不可恢复，--confirm 后将真正删除",
			})
			return nil
		}
		if _, e := client.PlaylistDelete(ids); e != nil {
			output.Fail(e)
		}
		renderMutation(false, map[string]any{"deleted_ids": ids})
		return nil
	},
}

var playlistAddSongCmd = &cobra.Command{
	Use:   "add-song",
	Short: "向歌单添加歌曲（写操作）",
	RunE: func(cmd *cobra.Command, args []string) error {
		if playlistPID == "" || playlistSongIDs == "" {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --id（或 --pid）或 --song-ids"))
		}
		songIDs := splitComma(playlistSongIDs)
		if len(songIDs) == 0 {
			output.Fail(output.NewError(output.CodeInvalidArgument, "--song-ids 无有效 id"))
		}
		// 上游 /playlist/tracks op=add 多首时逐首 prepend 到歌单头部，新歌之间顺序与传入相反。
		// cmd 层默认反转，保证「传正序得正序」（单首反转无影响）；--no-reverse 跳过反转。
		// client 如实透传 writtenOrder，不做入参改写（反转职责在 cmd）。
		writtenOrder := songIDs
		if !playlistNoReverse {
			writtenOrder = reverseStrings(songIDs)
		}
		dryRun, e := guardWrite(cmd)
		if e != nil {
			output.Fail(e)
		}
		payload := map[string]any{
			"pid":           playlistPID,
			"song_ids":      songIDs,
			"written_order": writtenOrder,
			"order":         "preserved",
		}
		if dryRun {
			renderMutation(true, payload)
			return nil
		}
		if _, e := client.PlaylistTracks("add", playlistPID, writtenOrder); e != nil {
			output.Fail(e)
		}
		payload["hint"] = addRemoveHint
		renderMutation(false, payload)
		return nil
	},
}

var playlistRemoveSongCmd = &cobra.Command{
	Use:   "remove-song",
	Short: "从歌单移除歌曲（写操作）",
	RunE: func(cmd *cobra.Command, args []string) error {
		if playlistPID == "" || playlistSongIDs == "" {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --id（或 --pid）或 --song-ids"))
		}
		songIDs := splitComma(playlistSongIDs)
		if len(songIDs) == 0 {
			output.Fail(output.NewError(output.CodeInvalidArgument, "--song-ids 无有效 id"))
		}
		// 删除顺序无关，不反转。
		dryRun, e := guardWrite(cmd)
		if e != nil {
			output.Fail(e)
		}
		payload := map[string]any{
			"pid":      playlistPID,
			"song_ids": songIDs,
		}
		if dryRun {
			renderMutation(true, payload)
			return nil
		}
		if _, e := client.PlaylistTracks("del", playlistPID, songIDs); e != nil {
			output.Fail(e)
		}
		payload["hint"] = addRemoveHint
		renderMutation(false, payload)
		return nil
	},
}

var playlistReorderSongsCmd = &cobra.Command{
	Use:   "reorder-songs",
	Short: "按专辑时间线重排歌单内歌曲顺序并写回（写操作）",
	RunE: func(cmd *cobra.Command, args []string) error {
		if playlistID == "" {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --id"))
		}
		if playlistBy != "album" {
			output.Fail(output.NewError(output.CodeInvalidArgument, "--by 仅支持 album（其他排序键留后续版本）"))
		}
		dryRun, e := guardWrite(cmd)
		if e != nil {
			output.Fail(e)
		}
		runReorderSongs(playlistID, dryRun)
		return nil
	},
}

// runReorderSongs 拉取歌单全量歌曲 → 并发回填专辑发布时间 → SortByAlbum 排序 → dry-run 预览或写回。
// 写回前重新拉一次校验 song_id 集合与排序时一致（design D4），不一致拒绝并提示。
func runReorderSongs(pid string, dryRun bool) {
	raw, e := client.PlaylistTrackAll(pid, 0, 0)
	if e != nil {
		output.Fail(e)
	}
	tracks, e := transform.SortTracksFromPlaylist(raw)
	if e != nil {
		output.Fail(e)
	}
	songs, e := transform.TracksFromPlaylist(raw)
	if e != nil {
		output.Fail(e)
	}
	enrichPublishTimes(tracks)
	sorted, err := transform.SortByAlbum(tracks)
	if err != nil {
		output.Fail(output.NewError(output.CodeUpstreamError, "排序失败: "+err.Error()))
	}
	songIDs, outTracks := reorderOutput(sorted, songs)

	if len(songIDs) == 0 {
		renderMutation(dryRun, map[string]any{"song_ids": songIDs, "tracks": outTracks})
		return
	}
	if dryRun {
		renderMutation(true, map[string]any{"song_ids": songIDs, "tracks": outTracks})
		return
	}

	// 写回前重新拉取，校验 song_id 集合未变（歌单可能被外部增删）。
	raw2, e := client.PlaylistTrackAll(pid, 0, 0)
	if e != nil {
		output.Fail(e)
	}
	recheck, e := transform.SortTracksFromPlaylist(raw2)
	if e != nil {
		output.Fail(e)
	}
	if !sameSongIDSet(tracks, recheck) {
		added, removed := songIDSetDiff(tracks, recheck)
		output.Fail(output.NewErrorWithHint(output.CodeUpstreamError,
			fmt.Sprintf("写回前一致性校验失败：歌单 song_id 集合与排序时不一致（外部新增 %d 首，移除 %d 首）", len(added), len(removed)),
			fmt.Sprintf("新增: %v；移除: %v。重新运行 --dry-run 获取最新顺序后再 --confirm", added, removed)))
	}
	if _, e := client.PlaylistReorderSongs(pid, songIDs); e != nil {
		output.Fail(e)
	}
	renderMutation(false, map[string]any{"song_ids": songIDs, "tracks": outTracks})
}

// enrichPublishTimes 并发为 SortTrack 回填专辑发布时间（design D5）。同专辑只查一次；
// 查不到（下架/404）的歌曲保持 PublishTime=0（排序时置中保持原相对序）并输出 stderr 警告（design D3，不静默丢弃）。
func enrichPublishTimes(tracks []transform.SortTrack) {
	distinct := []string{}
	seen := map[string]bool{}
	for _, t := range tracks {
		if t.AlbumID == "" || t.AlbumID == "0" || seen[t.AlbumID] {
			continue
		}
		seen[t.AlbumID] = true
		distinct = append(distinct, t.AlbumID)
	}
	var mu sync.Mutex
	pub := map[string]int64{}
	var wg sync.WaitGroup
	sem := make(chan struct{}, 3) // 限并发避免压垮上游（实测无限制会触发 HTTP 405）
	fetch := func(albumID string) {
		defer wg.Done()
		sem <- struct{}{}
		defer func() { <-sem }()
		// 上游对短时高频请求会瞬态返回 405，退避重试。
		var pubTime int64
		var lastErr *output.Error
		for attempt := 0; attempt < 3; attempt++ {
			raw, e := client.Album(albumID)
			if e == nil {
				if d, e2 := transform.AlbumFromDetail(raw); e2 == nil {
					pubTime = d.PublishTime
					lastErr = nil
					break
				} else {
					lastErr = e2
				}
			} else {
				lastErr = e
			}
			time.Sleep(500 * time.Millisecond)
		}
		if lastErr != nil {
			output.Warn(fmt.Sprintf("专辑 %s 发布时间获取失败（%s），其歌曲将保持原相对位置", albumID, lastErr.Message))
			return
		}
		mu.Lock()
		pub[albumID] = pubTime
		mu.Unlock()
	}
	for _, aid := range distinct {
		wg.Add(1)
		go fetch(aid)
	}
	wg.Wait()
	for i := range tracks {
		if pt, ok := pub[tracks[i].AlbumID]; ok {
			tracks[i].PublishTime = pt
		}
	}
}

// reorderOutput 把排序后的 SortTrack 映射为 song_ids 列表与精简 Song 列表（按 OrigIndex 取原 Song）。
func reorderOutput(sorted []transform.SortTrack, songs []transform.Song) ([]string, []transform.Song) {
	songIDs := make([]string, 0, len(sorted))
	out := make([]transform.Song, 0, len(sorted))
	for _, t := range sorted {
		songIDs = append(songIDs, t.SongID)
		if t.OrigIndex < len(songs) {
			out = append(out, songs[t.OrigIndex])
		}
	}
	return songIDs, out
}

// sameSongIDSet 比较两组 SortTrack 的 SongID 集合（含重复计数）是否相同。
func sameSongIDSet(a, b []transform.SortTrack) bool {
	if len(a) != len(b) {
		return false
	}
	m := map[string]int{}
	for _, t := range a {
		m[t.SongID]++
	}
	for _, t := range b {
		m[t.SongID]--
	}
	for _, c := range m {
		if c != 0 {
			return false
		}
	}
	return true
}

// songIDSetDiff 返回 cur 相对 base 的集合差异：added（cur 有 base 无，即外部新增）、removed（base 有 cur 无，即外部移除）。
func songIDSetDiff(base, cur []transform.SortTrack) (added, removed []string) {
	cb := map[string]int{}
	for _, t := range cur {
		cb[t.SongID]++
	}
	cbase := map[string]int{}
	for _, t := range base {
		cbase[t.SongID]++
	}
	for id, n := range cb {
		if cbase[id] < n {
			added = append(added, id)
		}
	}
	for id, n := range cbase {
		if cb[id] < n {
			removed = append(removed, id)
		}
	}
	return added, removed
}

var playlistReorderCmd = &cobra.Command{
	Use:   "reorder",
	Short: "调整用户歌单间顺序（写操作）",
	RunE: func(cmd *cobra.Command, args []string) error {
		ids := splitComma(playlistOrderStr)
		if len(ids) == 0 {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --order（逗号分隔的歌单 id 序列）"))
		}
		dryRun, e := guardWrite(cmd)
		if e != nil {
			output.Fail(e)
		}
		if dryRun {
			renderMutation(true, map[string]any{"order": ids})
			return nil
		}
		if _, e := client.PlaylistOrder(ids); e != nil {
			output.Fail(e)
		}
		renderMutation(false, map[string]any{"order": ids})
		return nil
	},
}

var playlistRenameCmd = &cobra.Command{
	Use:   "rename",
	Short: "改歌单名称（写操作）",
	RunE: func(cmd *cobra.Command, args []string) error {
		if playlistID == "" {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --id"))
		}
		if playlistName == "" {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --name"))
		}
		dryRun, e := guardWrite(cmd)
		if e != nil {
			output.Fail(e)
		}
		if dryRun {
			renderMutation(true, map[string]any{"id": playlistID, "name": playlistName})
			return nil
		}
		if _, e := client.PlaylistRename(playlistID, playlistName); e != nil {
			output.Fail(e)
		}
		renderMutation(false, map[string]any{"id": playlistID, "name": playlistName})
		return nil
	},
}

var playlistSetDescCmd = &cobra.Command{
	Use:   "set-desc",
	Short: "改歌单描述（写操作）",
	RunE: func(cmd *cobra.Command, args []string) error {
		if playlistID == "" {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --id"))
		}
		if playlistDesc == "" {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --desc"))
		}
		dryRun, e := guardWrite(cmd)
		if e != nil {
			output.Fail(e)
		}
		if dryRun {
			renderMutation(true, map[string]any{"id": playlistID, "desc": playlistDesc})
			return nil
		}
		if _, e := client.PlaylistSetDesc(playlistID, playlistDesc); e != nil {
			output.Fail(e)
		}
		renderMutation(false, map[string]any{"id": playlistID, "desc": playlistDesc})
		return nil
	},
}

var playlistSetTagsCmd = &cobra.Command{
	Use:   "set-tags",
	Short: "改歌单标签（写操作）",
	RunE: func(cmd *cobra.Command, args []string) error {
		if playlistID == "" {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --id"))
		}
		tags := splitComma(playlistTags)
		if len(tags) == 0 {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --tags（逗号分隔）"))
		}
		dryRun, e := guardWrite(cmd)
		if e != nil {
			output.Fail(e)
		}
		if dryRun {
			renderMutation(true, map[string]any{"id": playlistID, "tags": tags})
			return nil
		}
		if _, e := client.PlaylistSetTags(playlistID, tags); e != nil {
			output.Fail(e)
		}
		renderMutation(false, map[string]any{"id": playlistID, "tags": tags})
		return nil
	},
}

// addRemoveHint 是 add-song / remove-song 真实执行（非 dry-run）输出附带的提示：
// mutating:true 仅代表请求被上游接受，不代表已实际落盘（登录态失效时上游可能返回 body.code=200 但静默不写入）。
const addRemoveHint = "mutating:true 仅代表请求被上游接受，不代表已实际落盘；登录态失效时可能静默不写入，可用 playlist get 的 track_count 交叉确认"

// reverseStrings 返回入参切片的反转副本（不改原切片）。
func reverseStrings(s []string) []string {
	out := make([]string, len(s))
	for i, v := range s {
		out[len(s)-1-i] = v
	}
	return out
}

// newPlaylistIDFromRaw 尝试从 /playlist/create 响应解析新歌单 id（string）。
func newPlaylistIDFromRaw(raw json.RawMessage) string {
	var probe struct {
		ID       json.Number `json:"id"`
		Playlist struct {
			ID json.Number `json:"id"`
		} `json:"playlist"`
	}
	if e := transform.Decode(raw, &probe); e != nil {
		return ""
	}
	if probe.ID != "" {
		return probe.ID.String()
	}
	return probe.Playlist.ID.String()
}

func init() {
	playlistListCmd.Flags().StringVar(&playlistUID, "uid", "", "用户 id")
	addLimitOffset(playlistListCmd, &playlistLimit, &playlistOffset)
	playlistGetCmd.Flags().StringVar(&playlistID, "id", "", "歌单 id")
	playlistTracksCmd.Flags().StringVar(&playlistID, "id", "", "歌单 id")
	addLimitOffset(playlistTracksCmd, &playlistLimit, &playlistOffset)

	// 写命令
	playlistCreateCmd.Flags().StringVar(&playlistName, "name", "", "新歌单名称")
	addWriteFlags(playlistCreateCmd)
	playlistDeleteCmd.Flags().StringVar(&playlistDeleteID, "id", "", "歌单 id（逗号分隔多个）")
	addWriteFlags(playlistDeleteCmd)
	playlistAddSongCmd.Flags().StringVar(&playlistPID, "id", "", "目标歌单 id（--pid 为等价 alias，任给其一即可）")
	playlistAddSongCmd.Flags().StringVar(&playlistPID, "pid", "", "目标歌单 id（--id 的等价 alias）")
	playlistAddSongCmd.Flags().StringVar(&playlistSongIDs, "song-ids", "", "歌曲 id（逗号分隔多个）。默认保证「新歌之间顺序 = 传入顺序」；非空追加时新歌在歌单头部（上游 prepend 限制），需追加到尾部用 playlist reorder-songs")
	playlistAddSongCmd.Flags().BoolVar(&playlistNoReverse, "no-reverse", false, "跳过默认反转，原样发上游（调用方已手动按反序传入时使用）")
	addWriteFlags(playlistAddSongCmd)
	playlistRemoveSongCmd.Flags().StringVar(&playlistPID, "id", "", "目标歌单 id（--pid 为等价 alias，任给其一即可）")
	playlistRemoveSongCmd.Flags().StringVar(&playlistPID, "pid", "", "目标歌单 id（--id 的等价 alias）")
	playlistRemoveSongCmd.Flags().StringVar(&playlistSongIDs, "song-ids", "", "歌曲 id（逗号分隔多个）")
	addWriteFlags(playlistRemoveSongCmd)

	// Phase 3：重排与元数据编辑
	playlistReorderSongsCmd.Flags().StringVar(&playlistID, "id", "", "歌单 id")
	playlistReorderSongsCmd.Flags().StringVar(&playlistBy, "by", "album", "排序规则（本版本仅 album）")
	addWriteFlags(playlistReorderSongsCmd)
	playlistReorderCmd.Flags().StringVar(&playlistOrderStr, "order", "", "歌单 id 顺序（逗号分隔）")
	addWriteFlags(playlistReorderCmd)
	playlistRenameCmd.Flags().StringVar(&playlistID, "id", "", "歌单 id")
	playlistRenameCmd.Flags().StringVar(&playlistName, "name", "", "新名称")
	addWriteFlags(playlistRenameCmd)
	playlistSetDescCmd.Flags().StringVar(&playlistID, "id", "", "歌单 id")
	playlistSetDescCmd.Flags().StringVar(&playlistDesc, "desc", "", "新描述")
	addWriteFlags(playlistSetDescCmd)
	playlistSetTagsCmd.Flags().StringVar(&playlistID, "id", "", "歌单 id")
	playlistSetTagsCmd.Flags().StringVar(&playlistTags, "tags", "", "新标签（逗号分隔）")
	addWriteFlags(playlistSetTagsCmd)

	playlistCmd.AddCommand(playlistListCmd, playlistGetCmd, playlistTracksCmd,
		playlistCreateCmd, playlistDeleteCmd, playlistAddSongCmd, playlistRemoveSongCmd,
		playlistReorderSongsCmd, playlistReorderCmd, playlistRenameCmd,
		playlistSetDescCmd, playlistSetTagsCmd)
	rootCmd.AddCommand(playlistCmd)
}
