package cmd

import (
	"encoding/json"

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
	playlistName    string // create --name
	playlistDeleteID string // delete --id（逗号分隔多 id）
	playlistPID     string // add/remove-song --pid
	playlistSongIDs string // add/remove-song --song-ids（逗号分隔）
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
		list, e2 := transform.PlaylistsFromUser(raw, currentUID())
		if e2 != nil {
			output.Fail(e2)
		}
		output.Render(list)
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
		output.Render(map[string]any{"tracks": songs})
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
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --pid 或 --song-ids"))
		}
		songIDs := splitComma(playlistSongIDs)
		if len(songIDs) == 0 {
			output.Fail(output.NewError(output.CodeInvalidArgument, "--song-ids 无有效 id"))
		}
		dryRun, e := guardWrite(cmd)
		if e != nil {
			output.Fail(e)
		}
		if dryRun {
			renderMutation(true, map[string]any{"pid": playlistPID, "song_ids": songIDs})
			return nil
		}
		if _, e := client.PlaylistTracks("add", playlistPID, songIDs); e != nil {
			output.Fail(e)
		}
		renderMutation(false, map[string]any{"pid": playlistPID, "song_ids": songIDs})
		return nil
	},
}

var playlistRemoveSongCmd = &cobra.Command{
	Use:   "remove-song",
	Short: "从歌单移除歌曲（写操作）",
	RunE: func(cmd *cobra.Command, args []string) error {
		if playlistPID == "" || playlistSongIDs == "" {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --pid 或 --song-ids"))
		}
		songIDs := splitComma(playlistSongIDs)
		if len(songIDs) == 0 {
			output.Fail(output.NewError(output.CodeInvalidArgument, "--song-ids 无有效 id"))
		}
		dryRun, e := guardWrite(cmd)
		if e != nil {
			output.Fail(e)
		}
		if dryRun {
			renderMutation(true, map[string]any{"pid": playlistPID, "song_ids": songIDs})
			return nil
		}
		if _, e := client.PlaylistTracks("del", playlistPID, songIDs); e != nil {
			output.Fail(e)
		}
		renderMutation(false, map[string]any{"pid": playlistPID, "song_ids": songIDs})
		return nil
	},
}

// newPlaylistIDFromRaw 尝试从 /playlist/create 响应解析新歌单 id（string）。
// TODO(apply): 字段名待实测核对，先覆盖常见位置（顶层 id / playlist.id）。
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
	playlistAddSongCmd.Flags().StringVar(&playlistPID, "pid", "", "目标歌单 id")
	playlistAddSongCmd.Flags().StringVar(&playlistSongIDs, "song-ids", "", "歌曲 id（逗号分隔多个）")
	addWriteFlags(playlistAddSongCmd)
	playlistRemoveSongCmd.Flags().StringVar(&playlistPID, "pid", "", "目标歌单 id")
	playlistRemoveSongCmd.Flags().StringVar(&playlistSongIDs, "song-ids", "", "歌曲 id（逗号分隔多个）")
	addWriteFlags(playlistRemoveSongCmd)

	playlistCmd.AddCommand(playlistListCmd, playlistGetCmd, playlistTracksCmd,
		playlistCreateCmd, playlistDeleteCmd, playlistAddSongCmd, playlistRemoveSongCmd)
	rootCmd.AddCommand(playlistCmd)
}
