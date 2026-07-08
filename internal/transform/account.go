package transform

import (
	"encoding/json"

	"ncm-cli/internal/output"
)

// AccountStatus 是登录状态精简对象。
type AccountStatus struct {
	UserID   string `json:"user_id"`
	Nickname string `json:"nickname"`
}

// AccountStatusFromLogin 解析 /login/status；profile 为空返回 NOT_LOGGED_IN。
func AccountStatusFromLogin(raw json.RawMessage) (AccountStatus, *output.Error) {
	var resp struct {
		Data struct {
			Profile *struct {
				UserID   json.Number `json:"userId"`
				Nickname string      `json:"nickname"`
			} `json:"profile"`
		} `json:"data"`
	}
	if e := Decode(raw, &resp); e != nil {
		return AccountStatus{}, e
	}
	if resp.Data.Profile == nil {
		return AccountStatus{}, output.NewErrorWithHint(output.CodeNotLoggedIn,
			"未登录",
			"上游服务端需保持登录态，联系服务端重新登录后重试")
	}
	return AccountStatus{
		UserID:   resp.Data.Profile.UserID.String(),
		Nickname: resp.Data.Profile.Nickname,
	}, nil
}

// AccountDetailInfo 是账号详情精简对象。
type AccountDetailInfo struct {
	UserID        string `json:"user_id"`
	Nickname      string `json:"nickname"`
	VipType       int    `json:"vip_type"`
	Level         int    `json:"level"`
	PlaylistCount int    `json:"playlist_count"`
	Follows       int    `json:"follows"`
	Followeds     int    `json:"followeds"`
}

// AccountDetailFromUser 解析 /user/detail 的 { level, profile } 为账号详情对象。
func AccountDetailFromUser(raw json.RawMessage) (AccountDetailInfo, *output.Error) {
	var resp struct {
		Level int `json:"level"`
		Profile struct {
			UserID        json.Number `json:"userId"`
			Nickname      string      `json:"nickname"`
			VipType       int         `json:"vipType"`
			PlaylistCount int         `json:"playlistCount"`
			Follows       int         `json:"follows"`
			Followeds     int         `json:"followeds"`
		} `json:"profile"`
	}
	if e := Decode(raw, &resp); e != nil {
		return AccountDetailInfo{}, e
	}
	if resp.Profile.UserID == "" {
		return AccountDetailInfo{}, output.NewErrorWithHint(output.CodeNotLoggedIn,
			"未登录",
			"上游服务端需保持登录态，联系服务端重新登录后重试")
	}
	return AccountDetailInfo{
		UserID:        resp.Profile.UserID.String(),
		Nickname:      resp.Profile.Nickname,
		VipType:       resp.Profile.VipType,
		Level:         resp.Level,
		PlaylistCount: resp.Profile.PlaylistCount,
		Follows:       resp.Profile.Follows,
		Followeds:     resp.Profile.Followeds,
	}, nil
}
