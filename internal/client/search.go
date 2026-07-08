package client

import (
	"encoding/json"
	"net/url"

	"ncm-cli/internal/output"
)

// CloudSearch 调用 /cloudsearch?keywords=&limit=&offset=
func CloudSearch(keywords string, limit, offset int) (json.RawMessage, *output.Error) {
	q := url.Values{}
	q.Set("keywords", keywords)
	setPage(q, limit, offset)
	return Get("/cloudsearch", q)
}

// SearchSuggest 调用 /search/suggest?keywords=
func SearchSuggest(keywords string) (json.RawMessage, *output.Error) {
	q := url.Values{}
	q.Set("keywords", keywords)
	return Get("/search/suggest", q)
}
