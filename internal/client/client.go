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
// （--upstream flag 或 NCM_UPSTREAM 环境变量）。不写死，避免泄露私有部署地址。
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
	return parseResp(body, resp.StatusCode)
}

// Post 调用上游写端点。path 形如 "/like"；form 以 application/x-www-form-urlencoded 提交。
// 与 Get 共用 parseResp 的响应处理（HTTP 状态码判断、code 301/302 → NOT_LOGGED_IN、非法 JSON → UPSTREAM_ERROR）。
func Post(path string, form url.Values) (json.RawMessage, *output.Error) {
	if baseURL == "" {
		return nil, output.NewErrorWithHint(output.CodeInvalidArgument,
			"未配置上游地址",
			"用 --upstream <url> 或环境变量 NCM_UPSTREAM 指向你的 NeteaseCloudMusicApi Enhanced 实例")
	}
	resp, err := httpClient.PostForm(baseURL+path, form)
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
	return parseResp(body, resp.StatusCode)
}

// parseResp 处理上游响应体：HTTP 非 200 映射、上游 code 301/302 → NOT_LOGGED_IN、非法 JSON → UPSTREAM_ERROR。
// 供 Get/Post 共享，保证只读与写请求的错误语义一致。
func parseResp(body []byte, statusCode int) (json.RawMessage, *output.Error) {
	if statusCode != http.StatusOK {
		if statusCode == http.StatusNotFound {
			return nil, output.NewError(output.CodeNotFound, "上游资源不存在 (HTTP 404)")
		}
		if statusCode == 432 {
			// /recommend/songs/dislike 对不在今日日推池的 id 返回 HTTP 432 + {code:432,message:"今日暂无更多推荐"}。
			// 识别为语义错误而非笼统 UPSTREAM_ERROR，让 Agent 知道「该歌不在今日池」而非上游故障。
			return nil, output.NewError(output.CodeNoMoreRecommendation, upstreamMessage(body, "今日暂无更多推荐"))
		}
		return nil, output.NewError(output.CodeUpstreamError,
			fmt.Sprintf("上游返回 HTTP %d", statusCode))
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

// upstreamMessage 从响应体提取 message 字段；缺失或解析失败时返回 fallback。
// 用于把上游非 200 响应里的可读消息透传给 Agent，而非丢失成「上游返回 HTTP N」。
func upstreamMessage(body []byte, fallback string) string {
	var probe struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(body, &probe) == nil && probe.Message != "" {
		return probe.Message
	}
	return fallback
}

// ensureOK 校验写端点响应顶层 code：200 → nil；301/302 → NOT_LOGGED_IN；其他 → UPSTREAM_ERROR。
// 供 /like、/playlist/create、/playlist/delete 等顶层 code 响应复用（Post 已先行经 parseResp 拦截 301/302/非法 JSON，
// 此处兜底其他非 200 业务码，避免把失败当成功）。
func ensureOK(raw json.RawMessage) *output.Error {
	var probe struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return output.NewError(output.CodeUpstreamError, "上游响应非合法 JSON: "+err.Error())
	}
	switch probe.Code {
	case 200:
		return nil
	case 301, 302:
		return output.NewErrorWithHint(output.CodeNotLoggedIn, "未登录或登录态失效",
			"上游服务端需保持登录态，联系服务端重新登录后重试")
	default:
		msg := probe.Message
		if msg == "" {
			msg = fmt.Sprintf("上游返回 code %d", probe.Code)
		}
		return output.NewError(output.CodeUpstreamError, msg)
	}
}

// ensureTracksOK 校验 /playlist/tracks 的特殊包裹响应 {"status":200,"body":{"code":N,"message":...}}。
// 实际 code 在 body.code（与其它端点不同），非 200 会被当成功吞掉，故单独处理。
func ensureTracksOK(raw json.RawMessage) *output.Error {
	var probe struct {
		Body struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"body"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return output.NewError(output.CodeUpstreamError, "上游响应非合法 JSON: "+err.Error())
	}
	code := probe.Body.Code
	switch code {
	case 200:
		return nil
	case 301, 302:
		return output.NewErrorWithHint(output.CodeNotLoggedIn, "未登录或登录态失效",
			"上游服务端需保持登录态，联系服务端重新登录后重试")
	default:
		msg := probe.Body.Message
		if msg == "" {
			msg = fmt.Sprintf("上游返回 code %d", code)
		}
		return output.NewError(output.CodeUpstreamError, msg)
	}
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

// setNoCache 注入 timestamp 参数防上游缓存。写端点必须带，否则响应可能 stale（误报成功/失败）。
func setNoCache(form url.Values) {
	form.Set("timestamp", strconv.FormatInt(time.Now().UnixMilli(), 10))
}
