package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"ncm-cli/internal/client"
	"ncm-cli/internal/output"
	"ncm-cli/internal/transform"
)

var rawFlag bool

var rootCmd = &cobra.Command{
	Use:           "ncm-cli",
	Short:         "网易云音乐 CLI（面向 Agent）",
	Long:          "ncm-cli 把网易云音乐 API 转换为瘦身、可串联的结构化 JSON，供 Agent 使用。",
	SilenceErrors: true,
	SilenceUsage:  true,
	// Version 非空才会注册 --version flag；模板自定义为与 version 子命令一致的 JSON，
	// 不复用 cobra 默认的 `ncm-cli version <x>` 纯文本（违反统一输出契约）。
	Version: version,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		output.Fail(output.NewError(output.CodeInvalidArgument, err.Error()))
	}
}

func init() {
	// --version 输出与 `ncm-cli version` 一致的 JSON 包裹（非 cobra 默认纯文本）。
	rootCmd.SetVersionTemplate(`{"data":{"version":"` + version + `","commit":"` + commit + `","date":"` + date + `"}}` + "\n")

	rootCmd.PersistentFlags().BoolVar(&rawFlag, "raw", false,
		"直出上游原始 JSON（跳过瘦身转换，仍包裹在 {\"data\":...} 内）")
	rootCmd.PersistentFlags().String("upstream", "",
		"上游 NeteaseCloudMusicApi Enhanced 地址（如 http://host:3000），也可用环境变量 NCM_UPSTREAM")
	// --upstream 优先于 NCM_UPSTREAM。写命令的门控与上游检查交给 RunE 内的 guardWrite + client：
	// dry-run 不需上游、不发请求；无 flag 由 guardWrite 返回写操作 hint；--confirm 但未配上游由 client.Post 报错。
	// 只读命令仍在此强制上游配置（调用前拦截）。
	rootCmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		u, _ := cmd.Flags().GetString("upstream")
		if u == "" {
			u = os.Getenv("NCM_UPSTREAM")
		}
		if u == "" {
			if isWriteCmd(cmd) {
				return nil // 写命令按 dry-run/confirm 分流，上游缺失由 guardWrite/client 处理
			}
			if isLocalCmd(cmd) {
				return nil // 纯本地元命令（如 version）不触达上游
			}
			return fmt.Errorf("未配置上游地址：请用 --upstream <url> 或环境变量 NCM_UPSTREAM 指向你的 NeteaseCloudMusicApi Enhanced 实例")
		}
		client.SetBaseURL(u)
		return nil
	}
}

// isWriteCmd 判断命令是否注册了写操作门控 flag（--confirm/--dry-run）。
func isWriteCmd(cmd *cobra.Command) bool {
	return cmd.Flags().Lookup("confirm") != nil
}

// isLocalCmd 判断命令是否标记为纯本地（不触达上游），如 version。
func isLocalCmd(cmd *cobra.Command) bool {
	return cmd.Annotations["ncm-cli/local"] == "true"
}

// Raw 返回全局 --raw 标志值。
func Raw() bool { return rawFlag }

// contains 判断切片是否含某值。
func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

// splitComma 按逗号切分并去空白，返回非空项。
func splitComma(s string) []string {
	out := []string{}
	for _, f := range strings.Split(s, ",") {
		f = strings.TrimSpace(f)
		if f != "" {
			out = append(out, f)
		}
	}
	return out
}

// errField 返回字段级失败标注对象 {"error":{code,message}}，用于部分成功策略。
func errField(e *output.Error) map[string]any {
	return map[string]any{"error": map[string]any{"code": string(e.Code), "message": e.Message}}
}

// addLimitOffset 注册通用分页 flag。
func addLimitOffset(cmd *cobra.Command, limit, offset *int) {
	cmd.Flags().IntVar(limit, "limit", 30, "每页数量")
	cmd.Flags().IntVar(offset, "offset", 0, "偏移量")
}

// currentUID 返回当前登录用户 id；未登录或获取失败返回空串（调用方据此降级 is_own）。
func currentUID() string {
	raw, e := client.UserAccount()
	if e != nil {
		return ""
	}
	uid, _ := currentUIDFromRaw(raw)
	return uid
}

// currentUIDFromRaw 从 /user/account 响应提取当前用户 id；profile 为空返回 NOT_LOGGED_IN。
func currentUIDFromRaw(raw json.RawMessage) (string, *output.Error) {
	var resp struct {
		Profile struct {
			UserID json.Number `json:"userId"`
		} `json:"profile"`
	}
	if e := transform.Decode(raw, &resp); e != nil {
		return "", e
	}
	if resp.Profile.UserID == "" {
		return "", output.NewErrorWithHint(output.CodeNotLoggedIn, "未登录",
			"上游服务端需保持登录态，联系服务端重新登录后重试")
	}
	return resp.Profile.UserID.String(), nil
}
