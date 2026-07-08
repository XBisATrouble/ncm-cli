package client

import (
	"encoding/json"
	"net/url"

	"ncm-cli/internal/output"
)

// LoginStatus 调用 /login/status
func LoginStatus() (json.RawMessage, *output.Error) {
	return Get("/login/status", nil)
}

// UserAccount 调用 /user/account（当前登录账号）
func UserAccount() (json.RawMessage, *output.Error) {
	return Get("/user/account", nil)
}

// UserDetail 调用 /user/detail?uid=（账号详情，含 level/playlistCount/follows/followeds）
func UserDetail(uid string) (json.RawMessage, *output.Error) {
	q := url.Values{}
	q.Set("uid", uid)
	return Get("/user/detail", q)
}
