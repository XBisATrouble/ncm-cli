package cmd

import (
	"github.com/spf13/cobra"

	"ncm-cli/internal/client"
	"ncm-cli/internal/output"
	"ncm-cli/internal/transform"
)

var likeUID string

var likeCmd = &cobra.Command{
	Use:   "like",
	Short: "红心歌曲查询",
}

var likeListCmd = &cobra.Command{
	Use:   "list",
	Short: "查询红心歌曲 id 列表（需登录）",
	RunE: func(cmd *cobra.Command, args []string) error {
		if likeUID == "" {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --uid"))
		}
		raw, e := client.LikeList(likeUID)
		if e != nil {
			output.Fail(e)
		}
		if Raw() {
			output.RenderRaw(raw)
			return nil
		}
		ids, e2 := transform.SongIDsFromLikeList(raw)
		if e2 != nil {
			output.Fail(e2)
		}
		output.Render(map[string]any{"song_ids": ids})
		return nil
	},
}

func init() {
	likeListCmd.Flags().StringVar(&likeUID, "uid", "", "用户 id")
	likeCmd.AddCommand(likeListCmd)
	rootCmd.AddCommand(likeCmd)
}
