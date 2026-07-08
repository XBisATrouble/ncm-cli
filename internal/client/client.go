package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"ncm-cli/internal/output"
)

// baseURL 是上游 NeteaseCloudMusicApi Enhanced 的地址，由调用方通过 SetBaseURL 配置
//（--upstream flag 或 NCM_UPSTREAM 环境变量）。不写死，避免泄露私有部署地址。
var baseURL string

// SetBaseURL 设置上游地址，去掉尾部斜杠以便与 path 拼接。
func SetBaseURL(u string) {
	baseURL = strings.TrimRight(strings.TrimSpace(u), "/")
}

// BaseURL 返回当前配置的上游地址。
func BaseURL() string { return baseURL }

var httpClient = &http.Client{Timeout: 30 * time.Second}

// Get 调用上游端点。path 形如 "/song/detail"；query 为查询参数（中文转义与编码由本函数处理）。
// 返回完整上游响应 raw；网络失败、非 200、非法 JSON、需登录态分别映射为 *output.Error。
func Get(path string, query url.Values) (json.RawMessage, *output.Error) {
	if baseURL == "" {
		return nil, output.NewErrorWithHint(output.CodeInvalidArgument,
			"未配置上游地址",
			"用 --upstream <url> 或环境变量 NCM_UPSTREAM 指向你的 NeteaseCloudMusicApi Enhanced 实例")
	}
	u := baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	resp, err := httpClient.Get(u)
	if err != nil {
		return nil, output.NewErrorWithHint(output.CodeUpstreamError,
			"上游请求失败: "+err.Error(),
			"确认上游服务 "+baseURL+" 可达")
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, output.NewError(output.CodeUpstreamError, "读取上游响应失败: "+err.Error())
	}
	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusNotFound {
			return nil, output.NewError(output.CodeNotFound, "上游资源不存在 (HTTP 404)")
		}
		return nil, output.NewError(output.CodeUpstreamError,
			fmt.Sprintf("上游返回 HTTP %d", resp.StatusCode))
	}
	var probe struct {
		Code int `json:"code"`
	}
	if err := json.Unmarshal(body, &probe); err != nil {
		return nil, output.NewError(output.CodeUpstreamError, "上游响应非合法 JSON: "+err.Error())
	}
	// 上游 code 301/302 表示需登录。
	if probe.Code == 301 || probe.Code == 302 {
		return nil, output.NewErrorWithHint(output.CodeNotLoggedIn,
			"未登录或登录态失效",
			"上游服务端需保持登录态，联系服务端重新登录后重试")
	}
	return json.RawMessage(body), nil
}

// setPage 设置分页参数；0 值不传（用上游默认）。
func setPage(q url.Values, limit, offset int) {
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	if offset > 0 {
		q.Set("offset", strconv.Itoa(offset))
	}
}
