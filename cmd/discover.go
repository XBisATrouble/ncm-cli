package cmd

import (
	"github.com/spf13/cobra"

	"ncm-cli/internal/client"
	"ncm-cli/internal/output"
	"ncm-cli/internal/transform"
)

var discoverLimit int

var discoverCmd = &cobra.Command{
	Use:   "discover",
	Short: "发现/推荐",
}

var discoverDailySongsCmd = &cobra.Command{
	Use:   "daily-songs",
	Short: "每日推荐歌曲（需登录）",
	RunE: func(cmd *cobra.Command, args []string) error {
		raw, e := client.RecommendSongs()
		if e != nil {
			output.Fail(e)
		}
		if Raw() {
			output.RenderRaw(raw)
			return nil
		}
		songs, e2 := transform.SongsFromDaily(raw)
		if e2 != nil {
			output.Fail(e2)
		}
		output.Render(songs)
		return nil
	},
}

var discoverDailyPlaylistsCmd = &cobra.Command{
	Use:   "daily-playlists",
	Short: "每日推荐歌单（需登录）",
	RunE: func(cmd *cobra.Command, args []string) error {
		raw, e := client.RecommendResource()
		if e != nil {
			output.Fail(e)
		}
		if Raw() {
			output.RenderRaw(raw)
			return nil
		}
		list, e2 := transform.PlaylistsFromRecommend(raw, currentUID())
		if e2 != nil {
			output.Fail(e2)
		}
		output.Render(list)
		return nil
	},
}

var discoverFMCmd = &cobra.Command{
	Use:   "fm",
	Short: "私人 FM（需登录）",
	RunE: func(cmd *cobra.Command, args []string) error {
		raw, e := client.PersonalFM()
		if e != nil {
			output.Fail(e)
		}
		if Raw() {
			output.RenderRaw(raw)
			return nil
		}
		songs, e2 := transform.SongsFromFM(raw)
		if e2 != nil {
			output.Fail(e2)
		}
		output.Render(songs)
		return nil
	},
}

var discoverNewSongsCmd = &cobra.Command{
	Use:   "new-songs",
	Short: "推荐新音乐",
	RunE: func(cmd *cobra.Command, args []string) error {
		raw, e := client.PersonalizedNewsong(discoverLimit)
		if e != nil {
			output.Fail(e)
		}
		if Raw() {
			output.RenderRaw(raw)
			return nil
		}
		songs, e2 := transform.SongsFromNewsong(raw)
		if e2 != nil {
			output.Fail(e2)
		}
		output.Render(songs)
		return nil
	},
}

var discoverToplistCmd = &cobra.Command{
	Use:   "toplist",
	Short: "榜单列表",
	RunE: func(cmd *cobra.Command, args []string) error {
		raw, e := client.Toplist()
		if e != nil {
			output.Fail(e)
		}
		if Raw() {
			output.RenderRaw(raw)
			return nil
		}
		list, e2 := transform.ToplistsFromList(raw)
		if e2 != nil {
			output.Fail(e2)
		}
		output.Render(list)
		return nil
	},
}

func init() {
	discoverNewSongsCmd.Flags().IntVar(&discoverLimit, "limit", 10, "数量")
	discoverCmd.AddCommand(discoverDailySongsCmd, discoverDailyPlaylistsCmd, discoverFMCmd, discoverNewSongsCmd, discoverToplistCmd)
	rootCmd.AddCommand(discoverCmd)
}
