package cmd

import (
	"github.com/spf13/cobra"

	"ncm-cli/internal/client"
	"ncm-cli/internal/output"
	"ncm-cli/internal/transform"
)

var (
	accountLimit  int
	accountOffset int
	accountType   string
)

var accountCmd = &cobra.Command{
	Use:   "account",
	Short: "账号查询",
}

var accountStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "查询登录状态",
	RunE: func(cmd *cobra.Command, args []string) error {
		raw, e := client.LoginStatus()
		if e != nil {
			output.Fail(e)
		}
		if Raw() {
			output.RenderRaw(raw)
			return nil
		}
		st, e2 := transform.AccountStatusFromLogin(raw)
		if e2 != nil {
			output.Fail(e2)
		}
		output.Render(st)
		return nil
	},
}

var accountDetailCmd = &cobra.Command{
	Use:   "detail",
	Short: "查询账号详情（需登录）",
	RunE: func(cmd *cobra.Command, args []string) error {
		// 先取当前登录 uid（兼作登录校验）
		accRaw, e := client.UserAccount()
		if e != nil {
			output.Fail(e)
		}
		uid, ae := currentUIDFromRaw(accRaw)
		if ae != nil {
			output.Fail(ae)
		}
		raw, e := client.UserDetail(uid)
		if e != nil {
			output.Fail(e)
		}
		if Raw() {
			output.RenderRaw(raw)
			return nil
		}
		info, e2 := transform.AccountDetailFromUser(raw)
		if e2 != nil {
			output.Fail(e2)
		}
		output.Render(info)
		return nil
	},
}

var accountRecentCmd = &cobra.Command{
	Use:   "recent",
	Short: "查询最近播放（需登录）",
	RunE: func(cmd *cobra.Command, args []string) error {
		raw, e := client.RecentSongs(accountLimit)
		if e != nil {
			output.Fail(e)
		}
		if Raw() {
			output.RenderRaw(raw)
			return nil
		}
		songs, e2 := transform.RecentSongsFromResp(raw)
		if e2 != nil {
			output.Fail(e2)
		}
		// 上游 limit 疑似不生效（传 2 返回 300），客户端按 --limit 截断，不依赖上游 limit。
		if accountLimit > 0 && len(songs) > accountLimit {
			songs = songs[:accountLimit]
		}
		output.Render(songs)
		return nil
	},
}

var accountRecordCmd = &cobra.Command{
	Use:   "record",
	Short: "查询听歌排行（需登录）",
	RunE: func(cmd *cobra.Command, args []string) error {
		// 先取当前登录 uid（兼作登录校验）
		accRaw, e := client.UserAccount()
		if e != nil {
			output.Fail(e)
		}
		uid, ae := currentUIDFromRaw(accRaw)
		if ae != nil {
			output.Fail(ae)
		}
		recordType := 1 // week；type=1 周榜 / type=0 总榜
		if accountType == "all" {
			recordType = 0
		}
		raw, e := client.UserRecord(uid, recordType)
		if e != nil {
			output.Fail(e)
		}
		if Raw() {
			output.RenderRaw(raw)
			return nil
		}
		items, e2 := transform.UserRecordFromResp(raw)
		if e2 != nil {
			output.Fail(e2)
		}
		output.Render(items)
		return nil
	},
}

var accountAlbumsCmd = &cobra.Command{
	Use:   "albums",
	Short: "查询收藏专辑（需登录）",
	RunE: func(cmd *cobra.Command, args []string) error {
		raw, e := client.AlbumSublist(accountLimit, accountOffset)
		if e != nil {
			output.Fail(e)
		}
		if Raw() {
			output.RenderRaw(raw)
			return nil
		}
		albums, count, hasMore, e2 := transform.SubAlbumsFromResp(raw)
		if e2 != nil {
			output.Fail(e2)
		}
		total := int64(count)
		output.Render(map[string]any{
			"albums": albums,
			"page":   output.BuildPage(accountLimit, accountOffset, len(albums), &total, hasMore),
		})
		return nil
	},
}

var accountArtistsCmd = &cobra.Command{
	Use:   "artists",
	Short: "查询收藏歌手（需登录）",
	RunE: func(cmd *cobra.Command, args []string) error {
		raw, e := client.ArtistSublist(accountLimit, accountOffset)
		if e != nil {
			output.Fail(e)
		}
		if Raw() {
			output.RenderRaw(raw)
			return nil
		}
		artists, count, hasMore, e2 := transform.SubArtistsFromResp(raw)
		if e2 != nil {
			output.Fail(e2)
		}
		total := int64(count)
		output.Render(map[string]any{
			"artists": artists,
			"page":    output.BuildPage(accountLimit, accountOffset, len(artists), &total, hasMore),
		})
		return nil
	},
}

func init() {
	accountRecentCmd.Flags().IntVar(&accountLimit, "limit", 30, "数量（客户端截断，上游 limit 不生效）")
	accountRecordCmd.Flags().StringVar(&accountType, "type", "week", "榜单类型：week|all")
	addLimitOffset(accountAlbumsCmd, &accountLimit, &accountOffset)
	addLimitOffset(accountArtistsCmd, &accountLimit, &accountOffset)
	accountCmd.AddCommand(accountStatusCmd, accountDetailCmd, accountRecentCmd, accountRecordCmd, accountAlbumsCmd, accountArtistsCmd)
	rootCmd.AddCommand(accountCmd)
}
