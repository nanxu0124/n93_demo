package root_cause_analysis

import (
	"fmt"

	"github.com/ccfos/nightingale/v6/pd/common"
)

// Config 根因分析配置
type Config struct {
	Enabled        bool                        `json:"enabled"`
	HTTPClient     common.HTTPClientConfig     `json:"http_client"`
	ModelName      string                      `json:"model_name"`
	PromptTemplate string                      `json:"prompt_template"`
	MaxTokens      int                         `json:"max_tokens"`
	Temperature    float64                     `json:"temperature"`
	AnalysisDepth  string                      `json:"analysis_depth"` // shallow, deep, comprehensive
}

// Validate 验证配置
func (c *Config) Validate() error {
	if !c.Enabled {
		return nil
	}

	if c.HTTPClient.URL == "" {
		return fmt.Errorf("HTTP client URL is required")
	}

	if c.ModelName == "" {
		c.ModelName = "gpt-4" // 默认模型
	}

	if c.PromptTemplate == "" {
		c.PromptTemplate = GetDefaultPromptTemplate()
	}

	if c.HTTPClient.Timeout <= 0 {
		c.HTTPClient.Timeout = 60000 // 默认60秒
	}

	if c.HTTPClient.MaxRetries < 0 {
		c.HTTPClient.MaxRetries = 3 // 默认重试3次
	}

	if c.MaxTokens <= 0 {
		c.MaxTokens = 4000 // 默认4000个token
	}

	if c.Temperature < 0 || c.Temperature > 1 {
		c.Temperature = 0.3 // 默认温度
	}

	if c.AnalysisDepth == "" {
		c.AnalysisDepth = "comprehensive"
	}

	return nil
}

// GetDefaultConfig 获取默认配置
func GetDefaultConfig() *Config {
	return &Config{
		Enabled: true,
		HTTPClient: common.HTTPClientConfig{
			Timeout:       60000,
			MaxRetries:    3,
			SkipSSLVerify: false,
			Headers: map[string]string{
				"User-Agent":    "Nightingale-RCA/1.0",
				"Content-Type":  "application/json",
			},
		},
		ModelName:      "gpt-4",
		PromptTemplate: GetDefaultPromptTemplate(),
		MaxTokens:      4000,
		Temperature:    0.3,
		AnalysisDepth:  "comprehensive",
	}
}

// GetDefaultPromptTemplate 获取默认提示词模板
func GetDefaultPromptTemplate() string {
	return `You are an expert IT system root cause analysis specialist. Analyze the following alert events and provide detailed root cause analysis.

**Alert Context:**
- Aggregation ID: {{.AggrId}}
- Secondary Aggregation ID: {{.SecondaryAggrId}}
- Total Events: {{len .Events}}
- Analysis Depth: {{.AnalysisDepth}}

**Alert Events:**
{{range $index, $event := .Events}}
Event {{$index}}:
- ID: {{$event.Id}}
- Rule Name: {{$event.RuleName}}
- Severity: {{$event.Severity}}
- Trigger Time: {{$event.TriggerTime}}
- Tags: {{$event.TagsJSON}}
- Annotations: {{$event.AnnotationsJSON}}
- Note: {{$event.Note}}

{{end}}

**System Context:**
{{range $key, $value := .SystemContext}}
- {{$key}}: {{$value}}
{{end}}

Please provide a comprehensive root cause analysis including:

1. **Root Cause Identification:**
   - Primary root cause with confidence score (0-1)
   - Secondary potential causes
   - Evidence supporting each cause

2. **Impact Assessment:**
   - Affected systems/components
   - Business impact severity
   - Timeline of the incident

3. **Recommendations:**
   - Immediate actions (within 1 hour)
   - Short-term fixes (within 24 hours)  
   - Long-term improvements (within 1 month)

4. **Prevention Measures:**
   - Monitoring improvements
   - Process changes
   - Technical enhancements

Please format your response as structured JSON with the following schema:
{
  "root_causes": [
    {
      "id": "rc_1",
      "type": "infrastructure|application|network|dependency",
      "component": "component_name",
      "description": "detailed_description",
      "evidence": ["evidence1", "evidence2"],
      "confidence": 0.85,
      "impact": "high|medium|low",
      "timeline": [
        {
          "timestamp": 1234567890,
          "event": "event_description",
          "severity": "high|medium|low"
        }
      ]
    }
  ],
  "recommendations": [
    {
      "id": "rec_1",
      "type": "immediate|short_term|long_term",
      "priority": "high|medium|low",
      "action": "action_description",
      "description": "detailed_description",
      "steps": ["step1", "step2"],
      "resources": ["resource1", "resource2"]
    }
  ],
  "summary": "overall_analysis_summary",
  "confidence_score": 0.85,
  "analysis_method": "AI-powered pattern analysis"
}`
}