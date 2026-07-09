package cmd

import (
	"github.com/spf13/cobra"

	"ncm-cli/internal/client"
	"ncm-cli/internal/output"
	"ncm-cli/internal/transform"
)

var searchKeywords string

var searchCmd = &cobra.Command{
	Use:   "search",
	Short: "综合搜索歌曲",
	RunE: func(cmd *cobra.Command, args []string) error {
		if searchKeywords == "" {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --keywords"))
		}
		limit, _ := cmd.Flags().GetInt("limit")
		offset, _ := cmd.Flags().GetInt("offset")
		raw, e := client.CloudSearch(searchKeywords, limit, offset)
		if e != nil {
			output.Fail(e)
		}
		if Raw() {
			output.RenderRaw(raw)
			return nil
		}
		songs, total, e2 := transform.SongsFromSearch(raw)
		if e2 != nil {
			output.Fail(e2)
		}
		var hasMore bool
		if total != nil {
			hasMore = int64(offset)+int64(len(songs)) < *total
		} else {
			hasMore = len(songs) == limit // songCount 缺失时回退 returned==limit
		}
		output.Render(map[string]any{
			"songs": songs,
			"page":  output.BuildPage(limit, offset, len(songs), total, hasMore),
		})
		return nil
	},
}

var searchSuggestCmd = &cobra.Command{
	Use:   "suggest",
	Short: "搜索建议（歌曲/歌手/专辑）",
	RunE: func(cmd *cobra.Command, args []string) error {
		if searchKeywords == "" {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --keywords"))
		}
		raw, e := client.SearchSuggest(searchKeywords)
		if e != nil {
			output.Fail(e)
		}
		if Raw() {
			output.RenderRaw(raw)
			return nil
		}
		sug, e2 := transform.SuggestFromSearch(raw)
		if e2 != nil {
			output.Fail(e2)
		}
		output.Render(sug)
		return nil
	},
}

func init() {
	searchCmd.Flags().StringVar(&searchKeywords, "keywords", "", "搜索关键词")
	searchCmd.Flags().Int("limit", 30, "每页数量")
	searchCmd.Flags().Int("offset", 0, "偏移量")
	searchSuggestCmd.Flags().StringVar(&searchKeywords, "keywords", "", "搜索关键词")
	searchCmd.AddCommand(searchSuggestCmd)
	rootCmd.AddCommand(searchCmd)
}
