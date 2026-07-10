package output

// Code 是机器可读的错误类别字符串，供 Agent 编写分支逻辑。
type Code string

const (
	CodeNotLoggedIn          Code = "NOT_LOGGED_IN"
	CodeNotFound             Code = "NOT_FOUND"
	CodeInvalidArgument      Code = "INVALID_ARGUMENT"
	CodeUpstreamError        Code = "UPSTREAM_ERROR"
	CodeNoMoreRecommendation Code = "NO_MORE_RECOMMENDATION"
)

// ExitCode 把错误类别映射为进程退出码。
func (c Code) ExitCode() int {
	switch c {
	case CodeNotLoggedIn, CodeNotFound:
		return 1
	case CodeInvalidArgument:
		return 2
	case CodeUpstreamError, CodeNoMoreRecommendation:
		return 3
	default:
		return 1
	}
}

// Error 是 ncm-cli 统一的业务错误，承载机器可读 code 与可选 hint。
type Error struct {
	Code    Code
	Message string
	Hint    string
}

func (e *Error) Error() string { return e.Message }

func NewError(code Code, msg string) *Error {
	return &Error{Code: code, Message: msg}
}

func NewErrorWithHint(code Code, msg, hint string) *Error {
	return &Error{Code: code, Message: msg, Hint: hint}
}
