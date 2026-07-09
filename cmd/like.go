package cmd

import (
	"github.com/spf13/cobra"

	"ncm-cli/internal/client"
	"ncm-cli/internal/output"
	"ncm-cli/internal/transform"
)

var likeUID string
var likeSongID string // like/unlike --id

var likeCmd = &cobra.Command{
	Use:   "like",
	Short: "红心歌曲查询与写操作",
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

var likeLikeCmd = &cobra.Command{
	Use:   "like",
	Short: "喜欢歌曲（加入红心，写操作）",
	RunE: func(cmd *cobra.Command, args []string) error {
		if likeSongID == "" {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --id"))
		}
		dryRun, e := guardWrite(cmd)
		if e != nil {
			output.Fail(e)
		}
		if dryRun {
			renderMutation(true, map[string]any{"id": likeSongID, "liked": true})
			return nil
		}
		if _, e := client.Like(likeSongID); e != nil {
			output.Fail(e)
		}
		renderMutation(false, map[string]any{"id": likeSongID, "liked": true})
		return nil
	},
}

var likeUnlikeCmd = &cobra.Command{
	Use:   "unlike",
	Short: "取消喜欢歌曲（移出红心，写操作）",
	RunE: func(cmd *cobra.Command, args []string) error {
		if likeSongID == "" {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --id"))
		}
		dryRun, e := guardWrite(cmd)
		if e != nil {
			output.Fail(e)
		}
		if dryRun {
			renderMutation(true, map[string]any{"id": likeSongID, "liked": false})
			return nil
		}
		uid := currentUID()
		if uid == "" {
			output.Fail(output.NewErrorWithHint(output.CodeNotLoggedIn, "未登录",
				"取消喜欢需定位当前用户的红心歌单，请先在上游服务端登录"))
		}
		if _, e := client.Unlike(likeSongID, uid); e != nil {
			output.Fail(e)
		}
		renderMutation(false, map[string]any{"id": likeSongID, "liked": false})
		return nil
	},
}

func init() {
	likeListCmd.Flags().StringVar(&likeUID, "uid", "", "用户 id")
	likeLikeCmd.Flags().StringVar(&likeSongID, "id", "", "歌曲 id")
	addWriteFlags(likeLikeCmd)
	likeUnlikeCmd.Flags().StringVar(&likeSongID, "id", "", "歌曲 id")
	addWriteFlags(likeUnlikeCmd)
	likeCmd.AddCommand(likeListCmd, likeLikeCmd, likeUnlikeCmd)
	rootCmd.AddCommand(likeCmd)
}
