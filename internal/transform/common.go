package transform

import (
	"bytes"
	"encoding/json"

	"ncm-cli/internal/output"
)

// Decode 用 UseNumber 解码，确保大整数 id 不被 float64 截断丢精度。
func Decode(raw json.RawMessage, v any) *output.Error {
	dec := json.NewDecoder(bytes.NewReader([]byte(raw)))
	dec.UseNumber()
	if err := dec.Decode(v); err != nil {
		return output.NewError(output.CodeUpstreamError, "解析上游响应失败: "+err.Error())
	}
	return nil
}

// Artist 是歌曲/专辑等精简对象中通用的歌手引用。
type Artist struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Album 是歌曲精简对象中通用的专辑引用。
type Album struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Creator 是歌单精简对象中归一后的创建者引用。
type Creator struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// feeSemantic 把上游 fee 魔数翻译为语义值，原始魔数不暴露。
func feeSemantic(fee int) string {
	switch fee {
	case 0:
		return "free"
	case 1:
		return "vip"
	case 4:
		return "paid"
	case 8:
		return "nonmember"
	default:
		return "unknown"
	}
}

// rawArtist / rawAlbum 是上游歌曲对象中歌手/专辑子结构的原始形态，标准与旧版结构共用。
type rawArtist struct {
	ID   json.Number `json:"id"`
	Name string      `json:"name"`
}

type rawAlbum struct {
	ID   json.Number `json:"id"`
	Name string      `json:"name"`
}

func artistsTo(ar []rawArtist) []Artist {
	out := make([]Artist, 0, len(ar))
	for _, a := range ar {
		out = append(out, Artist{ID: a.ID.String(), Name: a.Name})
	}
	return out
}

func albumTo(al rawAlbum) Album {
	return Album{ID: al.ID.String(), Name: al.Name}
}
