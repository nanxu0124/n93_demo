package secondary_aggregation

import (
	"fmt"

	"github.com/ccfos/nightingale/v6/pd/common"
)

// Config 二级收敛配置
type Config struct {
	Enabled       bool                        `json:"enabled"`
	HTTPClient    common.HTTPClientConfig     `json:"http_client"`
	TimeWindow    int64                       `json:"time_window"`    // 时间窗口（秒）
	Threshold     float64                     `json:"threshold"`      // 相似度阈值
	MaxEventCount int                         `json:"max_event_count"` // 最大事件数量
}

// Validate 验证配置
func (c *Config) Validate() error {
	if !c.Enabled {
		return nil
	}

	if c.HTTPClient.URL == "" {
		return fmt.Errorf("HTTP client URL is required")
	}

	if c.HTTPClient.Timeout <= 0 {
		c.HTTPClient.Timeout = 30000 // 默认30秒
	}

	if c.HTTPClient.MaxRetries < 0 {
		c.HTTPClient.MaxRetries = 3 // 默认重试3次
	}

	if c.TimeWindow <= 0 {
		c.TimeWindow = 300 // 默认5分钟
	}

	if c.Threshold <= 0 || c.Threshold > 1 {
		c.Threshold = 0.8 // 默认80%相似度
	}

	if c.MaxEventCount <= 0 {
		c.MaxEventCount = 1000 // 默认最大1000个事件
	}

	return nil
}

// GetDefaultConfig 获取默认配置
func GetDefaultConfig() *Config {
	return &Config{
		Enabled: true,
		HTTPClient: common.HTTPClientConfig{
			Timeout:       30000,
			MaxRetries:    3,
			SkipSSLVerify: false,
			Headers: map[string]string{
				"User-Agent": "Nightingale-SecondaryAggregation/1.0",
			},
		},
		TimeWindow:    300,
		Threshold:     0.8,
		MaxEventCount: 1000,
	}
}