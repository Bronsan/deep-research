package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// ─── 轻量级 LLM 客户端 ──────────────────────────────────────────
type LLMClient struct {
	apiKey  string
	baseURL string
	model   string
}

func NewLLMClient() *LLMClient {
	return &LLMClient{
		apiKey:  os.Getenv("OPENAI_API_KEY"),
		baseURL: orDefault(os.Getenv("OPENAI_BASE_URL"), "https://api.openai.com/v1"),
		model:   orDefault(os.Getenv("LLM_MODEL"), "gpt-4o-mini"),
	}
}

func (c *LLMClient) Chat(systemPrompt, userMessage string, jsonMode bool) (string, error) {
	messages := []map[string]string{
		{"role": "system", "content": systemPrompt},
		{"role": "user", "content": userMessage},
	}

	body := map[string]interface{}{
		"model":       c.model,
		"messages":    messages,
		"temperature": 0.3,
		"max_tokens":  4096,
	}
	if jsonMode {
		body["response_format"] = map[string]string{"type": "json_object"}
	}

	jsonBody, _ := json.Marshal(body)
	req, err := http.NewRequest("POST", c.baseURL+"/chat/completions", bytes.NewReader(jsonBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("LLM request failed: %w", err)
	}
	defer resp.Body.Close()

	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("LLM error %d: %s", resp.StatusCode, string(data)[:200])
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return "", err
	}
	if len(result.Choices) == 0 {
		return "", fmt.Errorf("empty LLM response")
	}
	return strings.TrimSpace(result.Choices[0].Message.Content), nil
}

// ─── 模拟 LLM 响应（无 API Key 时使用） ──────────────────────────
func (c *LLMClient) Simulate(agentName, prompt string) string {
	// 返回有意义的结构化模拟数据
	switch agentName {
	case "researcher":
		return fmt.Sprintf(`[
  {"sourceUrl":"https://example.com/ai-trends-2026","title":"AI Trends 2026","rawSummary":"AI在2026年继续快速发展。大模型参数规模突破万亿，多模态能力成为标配。具身智能机器人出货量增长300%%。"},
  {"sourceUrl":"https://example.com/agent-pipeline","title":"Agent Pipeline Architecture","rawSummary":"多Agent协作系统在工业界落地加速。RouterAgent + Specialist模式成为主流架构。MCP协议被广泛采用。"},
  {"sourceUrl":"https://example.com/gpu-market","title":"GPU Market Analysis","rawSummary":"全球GPU市场规模预计2026年达到800亿美元。NVIDIA仍占80%%市场份额。中国GPU厂商市值增长200%%。"}
]`, prompt)
	case "analyst":
		return `{
  "keyTrends": [
    "大模型参数规模突破万亿级别",
    "多模态能力成为AI模型标配",
    "具身智能机器人出货量同比增长300%",
    "多Agent协作系统在工业界落地加速",
    "MCP协议成为Agent通信标准"
  ],
  "dataPoints": [
    "2026年全球GPU市场规模预计800亿美元",
    "NVIDIA仍占80%市场份额",
    "中国GPU厂商市值增长200%",
    "万亿参数模型训练成本降至500万美元以下"
  ],
  "conflictingInfo": "部分报告认为GPU市场增长将放缓至15%，但多数分析预测增速保持25%以上"
}`
	case "writer":
		return fmt.Sprintf(`# %s

## 核心摘要

本报告基于多源信息交叉验证，对%s进行了深度调研。报告涵盖关键趋势、数据支撑和矛盾分析。

## 趋势分析

- 大模型参数规模突破万亿级别，多模态能力成为标配
- 多Agent协作系统在工业界落地加速，MCP协议被广泛采用
- 具身智能机器人出货量同比增长300%

## 数据支撑

| 指标 | 数据 | 来源 |
|------|------|------|
| GPU市场规模 | 800亿美元 | Market Analysis |
| NVIDIA份额 | 80% | GPU Market Report |
| 中国GPU增长 | 200% | Asia Tech Watch |

## 矛盾分析

部分报告认为GPU市场增长将放缓至15%，但多数分析预测增速保持25%以上。差异主要源于对中国市场增速的预测分歧。

---

*报告由 AI Deep Research Pipeline 自动生成*`, prompt, prompt)
	default:
		return "{}"
	}
}

func orDefault(val, def string) string {
	if val == "" {
		return def
	}
	return val
}
