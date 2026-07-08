package cmd

import (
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
)

var playlistCmd = &cobra.Command{
	Use:   "playlist",
	Short: "歌单查询（读）",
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

func init() {
	playlistListCmd.Flags().StringVar(&playlistUID, "uid", "", "用户 id")
	addLimitOffset(playlistListCmd, &playlistLimit, &playlistOffset)
	playlistGetCmd.Flags().StringVar(&playlistID, "id", "", "歌单 id")
	playlistTracksCmd.Flags().StringVar(&playlistID, "id", "", "歌单 id")
	addLimitOffset(playlistTracksCmd, &playlistLimit, &playlistOffset)
	playlistCmd.AddCommand(playlistListCmd, playlistGetCmd, playlistTracksCmd)
	rootCmd.AddCommand(playlistCmd)
}
