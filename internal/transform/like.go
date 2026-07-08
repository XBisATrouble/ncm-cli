package transform

import (
	"encoding/json"

	"ncm-cli/internal/output"
)

// SongIDsFromLikeList 解析 /likelist 的 ids[] 为字符串 id 列表。
func SongIDsFromLikeList(raw json.RawMessage) ([]string, *output.Error) {
	var resp struct {
		IDs []json.Number `json:"ids"`
	}
	if e := Decode(raw, &resp); e != nil {
		return nil, e
	}
	out := make([]string, 0, len(resp.IDs))
	for _, id := range resp.IDs {
		out = append(out, id.String())
	}
	return out, nil
}
