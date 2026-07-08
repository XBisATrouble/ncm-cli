package cmd

import (
	"encoding/json"
	"fmt"
	"sync"

	"github.com/spf13/cobra"

	"ncm-cli/internal/client"
	"ncm-cli/internal/output"
	"ncm-cli/internal/transform"
)

var (
	songIDs       []string
	songFields    string
	songSimilarID string
)

var validSongFields = map[string]bool{
	"detail":     true,
	"url":        true,
	"lyric":      true,
	"lyric-word": true,
}

var songCmd = &cobra.Command{
	Use:   "song",
	Short: "歌曲查询",
}

var songGetCmd = &cobra.Command{
	Use:   "get",
	Short: "查询歌曲详情/播放地址/歌词（--fields 合并交付）",
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(songIDs) == 0 {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --id"))
		}
		fields, ferr := parseSongFields(songFields)
		if ferr != nil {
			output.Fail(ferr)
		}
		runSongGet(songIDs, fields)
		return nil
	},
}

var songSimilarCmd = &cobra.Command{
	Use:   "similar",
	Short: "查询相似歌曲",
	RunE: func(cmd *cobra.Command, args []string) error {
		if songSimilarID == "" {
			output.Fail(output.NewError(output.CodeInvalidArgument, "缺少必填参数 --id"))
		}
		raw, e := client.SimilarSong(songSimilarID)
		if e != nil {
			output.Fail(e)
		}
		if Raw() {
			output.RenderRaw(raw)
			return nil
		}
		songs, e2 := transform.SongsFromSimilar(raw)
		if e2 != nil {
			output.Fail(e2)
		}
		if len(songs) == 0 {
			output.Fail(output.NewError(output.CodeNotFound, "无相似歌曲或歌曲不存在"))
		}
		output.Render(songs)
		return nil
	},
}

func parseSongFields(s string) ([]string, *output.Error) {
	parts := splitComma(s)
	if len(parts) == 0 {
		return []string{"detail"}, nil
	}
	out := make([]string, 0, len(parts))
	for _, f := range parts {
		if !validSongFields[f] {
			return nil, output.NewError(output.CodeInvalidArgument,
				fmt.Sprintf("未知 --fields 值 %q，合法值: detail,url,lyric,lyric-word", f))
		}
		out = append(out, f)
	}
	return out, nil
}

func runSongGet(ids []string, fields []string) {
	if Raw() {
		runSongGetRaw(ids, fields)
		return
	}
	wantDetail := contains(fields, "detail")
	wantURL := contains(fields, "url")
	wantLyric := contains(fields, "lyric")
	wantLyricWord := contains(fields, "lyric-word")

	// detail 批量拉取
	var detailMap map[string]transform.Song
	var detailErr *output.Error
	if wantDetail {
		raw, e := client.SongDetail(ids)
		if e != nil {
			detailErr = e
		} else {
			songs, e2 := transform.SongsFromDetail(raw)
			if e2 != nil {
				detailErr = e2
			} else {
				detailMap = map[string]transform.Song{}
				for _, s := range songs {
					detailMap[s.ID] = s
				}
			}
		}
	}
	// detail 是主字段；单曲且整体失败直接失败
	if wantDetail && detailErr != nil && len(ids) == 1 {
		output.Fail(detailErr)
	}

	// url 批量拉取
	var urlMap map[string]transform.SongURL
	var urlErr *output.Error
	if wantURL {
		raw, e := client.SongURLV1(ids)
		if e != nil {
			urlErr = e
		} else {
			urls, e2 := transform.SongURLsFromV1(raw)
			if e2 != nil {
				urlErr = e2
			} else {
				urlMap = map[string]transform.SongURL{}
				for _, u := range urls {
					urlMap[u.ID] = u
				}
			}
		}
	}

	// lyric / lyric-word 按 id 并发拉取（部分成功：失败字段在对象内标注）
	var mu sync.Mutex
	lyrics := map[string]any{}
	lyricWords := map[string]any{}
	var wg sync.WaitGroup
	fetchLyric := func(id string) {
		defer wg.Done()
		raw, e := client.Lyric(id)
		var v any
		if e != nil {
			v = errField(e)
		} else if l, e2 := transform.LyricFromResp(raw); e2 != nil {
			v = errField(e2)
		} else {
			v = l
		}
		mu.Lock()
		lyrics[id] = v
		mu.Unlock()
	}
	fetchLyricWord := func(id string) {
		defer wg.Done()
		raw, e := client.LyricNew(id)
		var v any
		if e != nil {
			v = errField(e)
		} else if lw, e2 := transform.LyricWordFromResp(raw); e2 != nil {
			v = errField(e2)
		} else {
			v = lw
		}
		mu.Lock()
		lyricWords[id] = v
		mu.Unlock()
	}
	for _, id := range ids {
		if wantLyric {
			wg.Add(1)
			go fetchLyric(id)
		}
		if wantLyricWord {
			wg.Add(1)
			go fetchLyricWord(id)
		}
	}
	wg.Wait()

	// 合并交付
	items := make([]map[string]any, 0, len(ids))
	for _, id := range ids {
		obj := map[string]any{}
		if wantDetail {
			if detailErr != nil {
				obj["error"] = map[string]any{"code": string(detailErr.Code), "message": detailErr.Message}
			} else if base, ok := detailMap[id]; ok {
				obj["id"] = base.ID
				obj["name"] = base.Name
				obj["artists"] = base.Artists
				obj["album"] = base.Album
				obj["duration_ms"] = base.DurationMs
				obj["fee"] = base.Fee
				if len(base.Alias) > 0 {
					obj["alias"] = base.Alias
				}
			} else {
				if len(ids) == 1 {
					output.Fail(output.NewError(output.CodeNotFound, "歌曲 "+id+" 不存在"))
				}
				obj["error"] = map[string]any{"code": "NOT_FOUND", "message": "歌曲 " + id + " 不存在"}
			}
		}
		if wantURL {
			if urlErr != nil {
				obj["url"] = errField(urlErr)
			} else if u, ok := urlMap[id]; ok {
				obj["url"] = u
			} else {
				obj["url"] = map[string]any{"error": map[string]any{"code": "NOT_FOUND", "message": "无播放地址"}}
			}
		}
		if wantLyric {
			obj["lyric"] = lyrics[id]
		}
		if wantLyricWord {
			obj["lyric-word"] = lyricWords[id]
		}
		items = append(items, obj)
	}
	if len(ids) == 1 {
		output.Render(items[0])
	} else {
		output.Render(items)
	}
}

func runSongGetRaw(ids []string, fields []string) {
	data := map[string]any{}
	if contains(fields, "detail") {
		raw, e := client.SongDetail(ids)
		if e != nil {
			output.Fail(e)
		}
		data["detail"] = json.RawMessage(raw)
	}
	if contains(fields, "url") {
		raw, e := client.SongURLV1(ids)
		if e != nil {
			output.Fail(e)
		}
		data["url"] = json.RawMessage(raw)
	}
	if contains(fields, "lyric") {
		m := map[string]json.RawMessage{}
		for _, id := range ids {
			raw, e := client.Lyric(id)
			if e != nil {
				m[id] = json.RawMessage(errFieldJSON(e))
			} else {
				m[id] = raw
			}
		}
		data["lyric"] = m
	}
	if contains(fields, "lyric-word") {
		m := map[string]json.RawMessage{}
		for _, id := range ids {
			raw, e := client.LyricNew(id)
			if e != nil {
				m[id] = json.RawMessage(errFieldJSON(e))
			} else {
				m[id] = raw
			}
		}
		data["lyric-word"] = m
	}
	output.Render(data)
}

// errFieldJSON 返回字段级失败标注的 JSON 文本（用于 raw 模式 map[id]json.RawMessage）。
func errFieldJSON(e *output.Error) string {
	b, _ := json.Marshal(map[string]any{"error": map[string]any{"code": string(e.Code), "message": e.Message}})
	return string(b)
}

func init() {
	songGetCmd.Flags().StringSliceVar(&songIDs, "id", nil, "歌曲 id（可多次指定或逗号分隔）")
	songGetCmd.Flags().StringVar(&songFields, "fields", "detail", "字段: detail,url,lyric,lyric-word（逗号分隔）")
	songSimilarCmd.Flags().StringVar(&songSimilarID, "id", "", "歌曲 id")
	songCmd.AddCommand(songGetCmd, songSimilarCmd)
	rootCmd.AddCommand(songCmd)
}
