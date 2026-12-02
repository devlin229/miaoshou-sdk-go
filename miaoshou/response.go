package miaoshou

import (
	"encoding/json"
	"fmt"
)

// Response 是公共响应信封。业务方法可在后续对 Data 单独解码。
type Response struct {
	Result  string          `json:"result"`
	Code    string          `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

// APIError 表示 HTTP 成功但平台返回业务失败。
type APIError struct {
	Code    string
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("miaoshou: API error %s: %s", e.Code, e.Message)
}

// HTTPError 表示非 2xx 响应，Body 保留服务端返回的原始内容。
type HTTPError struct {
	StatusCode int
	Body       string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("miaoshou: HTTP status %d", e.StatusCode)
}
