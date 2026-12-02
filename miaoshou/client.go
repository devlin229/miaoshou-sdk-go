// Package miaoshou 提供妙手开放平台 SDK 的公共协议基础设施。
package miaoshou

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	DefaultBaseURL = "https://openapi-erp.91miaoshou.com"
	DefaultTimeout = 30 * time.Second
)

// Client 保存独立凭证。创建后可并发复用；自定义 Transport 也必须支持并发。
type Client struct {
	appKey     string
	appSecret  string
	baseURL    *url.URL
	httpClient *http.Client
}

// Option 配置 Client。
type Option func(*Client) error

// WithBaseURL 替换请求域名，地址只能包含 scheme 和 host，可用于本地调试。
func WithBaseURL(rawURL string) Option {
	return func(c *Client) error {
		u, err := url.Parse(rawURL)
		if err != nil || u == nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || u.User != nil || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
			return fmt.Errorf("miaoshou: base URL must be an HTTP(S) origin")
		}
		u.Path = ""
		c.baseURL = u
		return nil
	}
}

// WithHTTPClient 使用指定 HTTP 客户端的副本，共享其 Transport。
// Timeout 按传入值保留，0 表示无客户端超时；SDK 始终禁用重定向。
func WithHTTPClient(client *http.Client) Option {
	return func(c *Client) error {
		if client == nil {
			return fmt.Errorf("miaoshou: HTTP client must not be nil")
		}
		copyClient := *client
		c.httpClient = &copyClient
		return nil
	}
}

// NewClient 创建独立客户端，不发送请求，不维护全局单例。
func NewClient(appKey, appSecret string, options ...Option) (*Client, error) {
	if strings.TrimSpace(appKey) == "" || strings.TrimSpace(appSecret) == "" {
		return nil, fmt.Errorf("miaoshou: app key and app secret are required")
	}
	baseURL, _ := url.Parse(DefaultBaseURL)
	c := &Client{appKey: appKey, appSecret: appSecret, baseURL: baseURL, httpClient: &http.Client{Timeout: DefaultTimeout}}
	for _, option := range options {
		if option == nil {
			return nil, fmt.Errorf("miaoshou: option must not be nil")
		}
		if err := option(c); err != nil {
			return nil, err
		}
	}
	c.httpClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return c, nil
}

// Do 执行通用 POST 请求，将公共响应中的 data 解码到指针 out。
// body 为 nil 时发送空正文；out 为 nil 时忽略 data，但仍检查公共响应。
// path 必须以单个 / 开头，可带 query。失败不会自动重试。
func (c *Client) Do(ctx context.Context, path string, body, out any) error {
	return c.do(ctx, path, body, out, false)
}

// do 的 allowCodeOnly 仅用于文档明确以 code 判定、可能缺失 result 的接口。
func (c *Client) do(ctx context.Context, path string, body, out any, allowCodeOnly bool) error {
	if ctx == nil {
		return fmt.Errorf("miaoshou: context must not be nil")
	}
	ref, err := url.Parse(path)
	if err != nil || !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") || ref == nil || ref.IsAbs() || ref.Host != "" || strings.Contains(path, "#") {
		return fmt.Errorf("miaoshou: path must be an absolute path without host or fragment")
	}
	var payload []byte
	if body != nil {
		payload, err = json.Marshal(body)
		if err != nil {
			return fmt.Errorf("miaoshou: encode request: %w", err)
		}
	}
	target := *c.baseURL
	target.Path, target.RawPath, target.RawQuery, target.ForceQuery = ref.Path, ref.RawPath, ref.RawQuery, ref.ForceQuery
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target.String(), bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("miaoshou: create request: %w", err)
	}
	timestamp := time.Now().Unix()
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-app-key", c.appKey)
	req.Header.Set("x-timestamp", fmt.Sprint(timestamp))
	req.Header.Set("x-sign", Sign(c.appSecret, target.EscapedPath(), c.appKey, timestamp, payload))
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("miaoshou: send request: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("miaoshou: read response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &HTTPError{StatusCode: resp.StatusCode, Body: string(raw)}
	}
	var envelope Response
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return fmt.Errorf("miaoshou: decode response: %w", err)
	}
	message := envelope.Message
	if message == "" {
		message = envelope.Reason
	}
	apiError := &APIError{Code: envelope.Code, Message: message, Reason: envelope.Reason, Body: string(raw)}
	if allowCodeOnly {
		if envelope.Code == "" {
			return fmt.Errorf("miaoshou: missing response code")
		}
		if envelope.Code != "success" {
			return apiError
		}
	}
	switch envelope.Result {
	case "fail":
		return apiError
	case "success":
	case "":
		if !allowCodeOnly || envelope.Code == "" {
			return fmt.Errorf("miaoshou: missing response result")
		}
	default:
		return fmt.Errorf("miaoshou: unexpected response result %q", envelope.Result)
	}
	if out != nil {
		if err := json.Unmarshal(envelope.Data, out); err != nil {
			return fmt.Errorf("miaoshou: decode data: %w", err)
		}
	}
	return nil
}
