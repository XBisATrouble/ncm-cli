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

var discoverID string

var discoverDislikeCmd = &cobra.Command{
	Use:   "dislike",
	Short: "日推不喜欢（写操作，需登录）",
	RunE: func(cmd *cobra.Command, args []string) error {
		if discoverID == "" {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --id"))
		}
		dryRun, e := guardWrite(cmd)
		if e != nil {
			output.Fail(e)
		}
		if dryRun {
			renderMutation(true, map[string]any{"id": discoverID})
			return nil
		}
		raw, e := client.Dislike(discoverID)
		if e != nil {
			output.Fail(e) // 432「今日暂无更多推荐」已识别为 NO_MORE_RECOMMENDATION，非 UPSTREAM_ERROR
		}
		rep, e2 := transform.DislikeReplacementFromResp(raw)
		if e2 != nil {
			output.Fail(e2)
		}
		renderMutation(false, map[string]any{
			"id":          rep.Song.ID,
			"name":        rep.Song.Name,
			"artists":     rep.Song.Artists,
			"album":       rep.Song.Album,
			"duration_ms": rep.Song.DurationMs,
			"fee":         rep.Song.Fee,
			"alias":       rep.Song.Alias,
			"position":    rep.Position,
		})
		return nil
	},
}

var discoverFmTrashCmd = &cobra.Command{
	Use:   "fm-trash",
	Short: "移入私人 FM 垃圾桶（写操作，需登录）",
	RunE: func(cmd *cobra.Command, args []string) error {
		if discoverID == "" {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --id"))
		}
		dryRun, e := guardWrite(cmd)
		if e != nil {
			output.Fail(e)
		}
		if dryRun {
			renderMutation(true, map[string]any{"id": discoverID})
			return nil
		}
		raw, e := client.FmTrash(discoverID)
		if e != nil {
			output.Fail(e)
		}
		res, e2 := transform.FmTrashFromResp(raw, discoverID)
		if e2 != nil {
			output.Fail(e2)
		}
		renderMutation(false, map[string]any{
			"id":    res.ID,
			"count": res.Count,
			"songs": res.Songs,
		})
		return nil
	},
}

func init() {
	discoverNewSongsCmd.Flags().IntVar(&discoverLimit, "limit", 10, "数量")
	discoverDislikeCmd.Flags().StringVar(&discoverID, "id", "", "歌曲 id（须为今日日推现存 id，否则上游返回 432）")
	addWriteFlags(discoverDislikeCmd)
	discoverFmTrashCmd.Flags().StringVar(&discoverID, "id", "", "歌曲 id")
	addWriteFlags(discoverFmTrashCmd)
	discoverCmd.AddCommand(discoverDailySongsCmd, discoverDailyPlaylistsCmd, discoverFMCmd, discoverNewSongsCmd, discoverToplistCmd, discoverDislikeCmd, discoverFmTrashCmd)
	rootCmd.AddCommand(discoverCmd)
}
