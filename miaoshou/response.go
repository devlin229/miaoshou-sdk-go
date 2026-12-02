package miaoshou

import "encoding/json"

// Response 是公共响应信封。业务方法可在后续对 Data 单独解码。
type Response struct {
	Result  string          `json:"result"`
	Code    string          `json:"code"`
	Message string          `json:"message"`
	Reason  string          `json:"reason"`
	Data    json.RawMessage `json:"data"`
}

// APIError 表示 HTTP 成功但平台返回业务失败，Error 原样返回响应正文。
type APIError struct {
	Code    string
	Message string
	Reason  string
	Body    string
}

func (e *APIError) Error() string {
	return e.Body
}

// HTTPError 表示非 2xx 响应，Body 保留服务端返回的原始内容。
type HTTPError struct {
	StatusCode int
	Body       string
}

func (e *HTTPError) Error() string {
	return e.Body
}
