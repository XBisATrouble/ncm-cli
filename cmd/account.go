package cmd

import (
	"github.com/spf13/cobra"

	"ncm-cli/internal/client"
	"ncm-cli/internal/output"
	"ncm-cli/internal/transform"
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

func init() {
	accountCmd.AddCommand(accountStatusCmd, accountDetailCmd)
	rootCmd.AddCommand(accountCmd)
}
