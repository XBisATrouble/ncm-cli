package cmd

import (
	"github.com/spf13/cobra"

	"ncm-cli/internal/client"
	"ncm-cli/internal/output"
	"ncm-cli/internal/transform"
)

var (
	artistID     string
	artistLimit  int
	artistOffset int
)

var artistCmd = &cobra.Command{
	Use:   "artist",
	Short: "歌手查询",
}

var artistGetCmd = &cobra.Command{
	Use:   "get",
	Short: "查询歌手详情",
	RunE: func(cmd *cobra.Command, args []string) error {
		if artistID == "" {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --id"))
		}
		raw, e := client.ArtistDetail(artistID)
		if e != nil {
			output.Fail(e)
		}
		if Raw() {
			output.RenderRaw(raw)
			return nil
		}
		a, e2 := transform.ArtistFromDetail(raw)
		if e2 != nil {
			output.Fail(e2)
		}
		output.Render(a)
		return nil
	},
}

var artistHotSongsCmd = &cobra.Command{
	Use:   "hot-songs",
	Short: "查询歌手热门歌曲（Top 50）",
	RunE: func(cmd *cobra.Command, args []string) error {
		if artistID == "" {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --id"))
		}
		raw, e := client.ArtistTopSong(artistID)
		if e != nil {
			output.Fail(e)
		}
		if Raw() {
			output.RenderRaw(raw)
			return nil
		}
		songs, e2 := transform.SongsFromList(raw)
		if e2 != nil {
			output.Fail(e2)
		}
		output.Render(songs)
		return nil
	},
}

var artistAllSongsCmd = &cobra.Command{
	Use:   "all-songs",
	Short: "查询歌手全部歌曲",
	RunE: func(cmd *cobra.Command, args []string) error {
		if artistID == "" {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --id"))
		}
		raw, e := client.ArtistSongs(artistID, artistLimit, artistOffset)
		if e != nil {
			output.Fail(e)
		}
		if Raw() {
			output.RenderRaw(raw)
			return nil
		}
		songs, e2 := transform.SongsFromList(raw)
		if e2 != nil {
			output.Fail(e2)
		}
		output.Render(songs)
		return nil
	},
}

var artistAlbumsCmd = &cobra.Command{
	Use:   "albums",
	Short: "查询歌手专辑列表",
	RunE: func(cmd *cobra.Command, args []string) error {
		if artistID == "" {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --id"))
		}
		raw, e := client.ArtistAlbum(artistID, artistLimit, artistOffset)
		if e != nil {
			output.Fail(e)
		}
		if Raw() {
			output.RenderRaw(raw)
			return nil
		}
		albums, e2 := transform.AlbumsFromArtist(raw)
		if e2 != nil {
			output.Fail(e2)
		}
		output.Render(albums)
		return nil
	},
}

var artistSimilarCmd = &cobra.Command{
	Use:   "similar",
	Short: "查询相似歌手（需登录）",
	RunE: func(cmd *cobra.Command, args []string) error {
		if artistID == "" {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --id"))
		}
		raw, e := client.SimiArtist(artistID)
		if e != nil {
			output.Fail(e)
		}
		if Raw() {
			output.RenderRaw(raw)
			return nil
		}
		artists, e2 := transform.SimilarArtistsFromResp(raw)
		if e2 != nil {
			output.Fail(e2)
		}
		output.Render(artists)
		return nil
	},
}

func init() {
	artistGetCmd.Flags().StringVar(&artistID, "id", "", "歌手 id")
	artistHotSongsCmd.Flags().StringVar(&artistID, "id", "", "歌手 id")
	artistAllSongsCmd.Flags().StringVar(&artistID, "id", "", "歌手 id")
	artistAlbumsCmd.Flags().StringVar(&artistID, "id", "", "歌手 id")
	artistSimilarCmd.Flags().StringVar(&artistID, "id", "", "歌手 id")
	addLimitOffset(artistAllSongsCmd, &artistLimit, &artistOffset)
	addLimitOffset(artistAlbumsCmd, &artistLimit, &artistOffset)
	artistCmd.AddCommand(artistGetCmd, artistHotSongsCmd, artistAllSongsCmd, artistAlbumsCmd, artistSimilarCmd)
	rootCmd.AddCommand(artistCmd)
}
