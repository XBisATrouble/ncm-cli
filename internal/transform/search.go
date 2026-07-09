package transform

import (
	"encoding/json"

	"ncm-cli/internal/output"
)

// SearchSuggestItem 是搜索建议中的歌曲/歌手/专辑引用。
type SearchSuggestItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// SearchSuggest 是搜索建议精简对象。
type SearchSuggest struct {
	Songs   []SearchSuggestItem `json:"songs"`
	Artists []SearchSuggestItem `json:"artists"`
	Albums  []SearchSuggestItem `json:"albums"`
}

// SongsFromSearch 解析 /cloudsearch 的 result.songs[] 为标准 song 数组，并保留上游
// result.songCount 作为分页总数（songCount 缺失时返回 nil，由调用方降级为 has_more=returned==limit）。
func SongsFromSearch(raw json.RawMessage) ([]Song, *int64, *output.Error) {
	var resp struct {
		Result struct {
			Songs     []rawSong `json:"songs"`
			SongCount *int64    `json:"songCount"`
		} `json:"result"`
	}
	if e := Decode(raw, &resp); e != nil {
		return nil, nil, e
	}
	out := make([]Song, 0, len(resp.Result.Songs))
	for _, s := range resp.Result.Songs {
		out = append(out, s.toSong())
	}
	return out, resp.Result.SongCount, nil
}

// SuggestFromSearch 解析 /search/suggest 的 result.{songs,artists,albums}。
func SuggestFromSearch(raw json.RawMessage) (SearchSuggest, *output.Error) {
	var resp struct {
		Result struct {
			Songs   []struct {
				ID   json.Number `json:"id"`
				Name string      `json:"name"`
			} `json:"songs"`
			Artists []struct {
				ID   json.Number `json:"id"`
				Name string      `json:"name"`
			} `json:"artists"`
			Albums []struct {
				ID   json.Number `json:"id"`
				Name string      `json:"name"`
			} `json:"albums"`
		} `json:"result"`
	}
	if e := Decode(raw, &resp); e != nil {
		return SearchSuggest{}, e
	}
	toItems := func(items []struct {
		ID   json.Number `json:"id"`
		Name string      `json:"name"`
	}) []SearchSuggestItem {
		out := make([]SearchSuggestItem, 0, len(items))
		for _, it := range items {
			out = append(out, SearchSuggestItem{ID: it.ID.String(), Name: it.Name})
		}
		return out
	}
	return SearchSuggest{
		Songs:   toItems(resp.Result.Songs),
		Artists: toItems(resp.Result.Artists),
		Albums:  toItems(resp.Result.Albums),
	}, nil
}
