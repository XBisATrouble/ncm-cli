package cmd

import (
	"github.com/spf13/cobra"

	"ncm-cli/internal/output"
)

// 版本信息变量：默认占位值，构建时由 goreleaser 经 ldflags 注入实际值
// （-X ncm-cli/cmd.version=... 等）。未注入时为 dev/none/unknown。
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

// versionInfo 是 version 子命令与 --version 共同输出的 payload。
type versionInfo struct {
	Version string `json:"version"`
	Commit  string `json:"commit"`
	Date    string `json:"date"`
}

// Version 返回当前版本信息。
func Version() versionInfo {
	return versionInfo{Version: version, Commit: commit, Date: date}
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "输出版本信息",
	// 纯本地元命令，不触达上游，标记后跳过 PersistentPreRunE 的上游配置检查。
	Annotations: map[string]string{"ncm-cli/local": "true"},
	RunE: func(cmd *cobra.Command, args []string) error {
		output.Render(Version())
		return nil
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
