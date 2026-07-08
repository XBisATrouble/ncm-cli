package cmd

import (
	"github.com/spf13/cobra"

	"ncm-cli/internal/client"
	"ncm-cli/internal/output"
	"ncm-cli/internal/transform"
)

var (
	albumID     string
	albumLimit  int
	albumOffset int
)

var albumCmd = &cobra.Command{
	Use:   "album",
	Short: "专辑查询",
}

var albumGetCmd = &cobra.Command{
	Use:   "get",
	Short: "查询专辑详情（含曲目）",
	RunE: func(cmd *cobra.Command, args []string) error {
		if albumID == "" {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --id"))
		}
		raw, e := client.Album(albumID)
		if e != nil {
			output.Fail(e)
		}
		if Raw() {
			output.RenderRaw(raw)
			return nil
		}
		a, e2 := transform.AlbumFromDetail(raw)
		if e2 != nil {
			output.Fail(e2)
		}
		output.Render(a)
		return nil
	},
}

var albumNewCmd = &cobra.Command{
	Use:   "new",
	Short: "查询新碟上架",
	RunE: func(cmd *cobra.Command, args []string) error {
		raw, e := client.AlbumNew(albumLimit, albumOffset)
		if e != nil {
			output.Fail(e)
		}
		if Raw() {
			output.RenderRaw(raw)
			return nil
		}
		albums, e2 := transform.AlbumsFromNew(raw)
		if e2 != nil {
			output.Fail(e2)
		}
		output.Render(albums)
		return nil
	},
}

func init() {
	albumGetCmd.Flags().StringVar(&albumID, "id", "", "专辑 id")
	addLimitOffset(albumNewCmd, &albumLimit, &albumOffset)
	albumCmd.AddCommand(albumGetCmd, albumNewCmd)
	rootCmd.AddCommand(albumCmd)
}
