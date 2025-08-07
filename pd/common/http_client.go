package common

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/toolkits/pkg/logger"
)

// HTTPClient 封装的HTTP客户端
type HTTPClient struct {
	client *http.Client
	config *HTTPClientConfig
}

// NewHTTPClient 创建新的HTTP客户端
func NewHTTPClient(config *HTTPClientConfig) *HTTPClient {
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: config.SkipSSLVerify},
	}

	if config.Proxy != "" {
		proxyURL, err := url.Parse(config.Proxy)
		if err != nil {
			logger.Errorf("Failed to parse proxy url: %v", err)
		} else {
			transport.Proxy = http.ProxyURL(proxyURL)
		}
	}

	client := &http.Client{
		Timeout:   time.Duration(config.Timeout) * time.Millisecond,
		Transport: transport,
	}

	return &HTTPClient{
		client: client,
		config: config,
	}
}

// PostJSON 发送JSON POST请求
func (h *HTTPClient) PostJSON(endpoint string, payload interface{}) (*APIResponse, error) {
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %v", err)
	}

	url := h.config.URL
	if endpoint != "" {
		url = fmt.Sprintf("%s/%s", h.config.URL, endpoint)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	// 设置默认请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	// 添加自定义请求头
	for k, v := range h.config.Headers {
		req.Header.Set(k, v)
	}

	return h.doRequest(req)
}

// doRequest 执行HTTP请求
func (h *HTTPClient) doRequest(req *http.Request) (*APIResponse, error) {
	var lastErr error
	
	for attempt := 0; attempt <= h.config.MaxRetries; attempt++ {
		if attempt > 0 {
			logger.Warningf("Retrying request (attempt %d/%d)", attempt, h.config.MaxRetries)
			time.Sleep(time.Duration(attempt) * time.Second) // 指数退避
		}

		resp, err := h.client.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("failed to send request: %v", err)
			continue
		}

		defer resp.Body.Close()

		// 读取响应体
		bodyBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			lastErr = fmt.Errorf("failed to read response body: %v", err)
			continue
		}

		// 检查HTTP状态码
		if resp.StatusCode >= 400 {
			lastErr = fmt.Errorf("HTTP error %d: %s", resp.StatusCode, string(bodyBytes))
			if resp.StatusCode >= 500 {
				continue // 5xx错误可以重试
			}
			break // 4xx错误不重试
		}

		// 解析响应
		var apiResp APIResponse
		if err := json.Unmarshal(bodyBytes, &apiResp); err != nil {
			// 如果无法解析为标准格式，返回原始数据
			return &APIResponse{
				Success:   true,
				Data:      string(bodyBytes),
				Timestamp: time.Now().Unix(),
			}, nil
		}

		apiResp.Timestamp = time.Now().Unix()
		return &apiResp, nil
	}

	return nil, fmt.Errorf("request failed after %d attempts: %v", h.config.MaxRetries+1, lastErr)
}

// Get 发送GET请求
func (h *HTTPClient) Get(endpoint string, params map[string]string) (*APIResponse, error) {
	requestURL := h.config.URL
	if endpoint != "" {
		requestURL = fmt.Sprintf("%s/%s", h.config.URL, endpoint)
	}

	// 添加查询参数
	if len(params) > 0 {
		u, err := url.Parse(requestURL)
		if err != nil {
			return nil, fmt.Errorf("invalid URL: %v", err)
		}
		
		q := u.Query()
		for k, v := range params {
			q.Set(k, v)
		}
		u.RawQuery = q.Encode()
		requestURL = u.String()
	}

	req, err := http.NewRequest("GET", requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	// 添加自定义请求头
	for k, v := range h.config.Headers {
		req.Header.Set(k, v)
	}

	return h.doRequest(req)
}

// Close 关闭客户端
func (h *HTTPClient) Close() error {
	if h.client != nil {
		h.client.CloseIdleConnections()
	}
	return nil
}

// IsRetryableError 判断是否为可重试的错误
func IsRetryableError(err error) bool {
	if err == nil {
		return false
	}
	
	// 可以根据具体的错误类型来判断是否可重试
	// 例如网络超时、连接被拒绝等
	return true
}