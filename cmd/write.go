package cmd

import (
	"github.com/spf13/cobra"

	"ncm-cli/internal/output"
)

// writeConfirm 标记写命令是否真实执行（预声明式，非交互确认）。
var writeConfirm bool

// writeDryRun 标记写命令是否仅预览（不向上游发写请求）。
var writeDryRun bool

// addWriteFlags 为写命令统一注册 --confirm 与 --dry-run。
func addWriteFlags(cmd *cobra.Command) {
	cmd.Flags().BoolVar(&writeConfirm, "confirm", false, "真实执行写操作（默认拒绝，须显式声明）")
	cmd.Flags().BoolVar(&writeDryRun, "dry-run", false, "仅预览将要执行的操作，不向上游发送写请求")
}

// guardWrite 校验写操作三态门控：
//   - 无任一 flag → INVALID_ARGUMENT + hint（防止误触）
//   - 带 --dry-run（含与 --confirm 同给）→ dryRun=true（预览语义更安全，优先于 --confirm）
//   - 仅 --confirm → dryRun=false（真实执行）
func guardWrite(cmd *cobra.Command) (bool, *output.Error) {
	confirm, _ := cmd.Flags().GetBool("confirm")
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	if !confirm && !dryRun {
		return false, output.NewErrorWithHint(output.CodeInvalidArgument,
			"写操作需显式 --confirm 才会执行",
			"加 --dry-run 仅预览将要执行的操作，或加 --confirm 真实执行")
	}
	if dryRun {
		return true, nil
	}
	return false, nil
}

// renderMutation 给写操作 payload 注入 mutating/dry_run 标记后走 output.Render：
//   - dry-run 时注入 mutating:false + dry_run:true（明确「没真写」）
//   - 真实执行时注入 mutating:true
func renderMutation(dryRun bool, payload map[string]any) {
	if payload == nil {
		payload = map[string]any{}
	}
	if dryRun {
		payload["mutating"] = false
		payload["dry_run"] = true
	} else {
		payload["mutating"] = true
	}
	output.Render(payload)
}
