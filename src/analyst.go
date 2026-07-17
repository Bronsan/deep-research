package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ─── Stage 2: AnalystAgent ──────────────────────────────────────

const analystPrompt = `你是一个冷酷无情的数据分析师。不要任何废话，从给定的混乱文本中提取核心趋势、关键数据支撑，并严格以 JSON 格式输出。

输出格式必须严格遵守：
{
  "keyTrends": ["趋势1", "趋势2", ...],
  "dataPoints": ["数据1: 具体数值", "数据2: 具体数值", ...],
  "conflictingInfo": "如果有矛盾信息请描述，没有则为空字符串"
}`

type AnalystAgent struct {
	llm *LLMClient
}

func NewAnalystAgent(llm *LLMClient) *AnalystAgent {
	return &AnalystAgent{llm: llm}
}

func (a *AnalystAgent) Analyze(rawData []RawResearchData) (*AnalyzedInsights, error) {
	// 拼接所有原始数据
	var text strings.Builder
	for _, d := range rawData {
		text.WriteString(fmt.Sprintf("URL: %s\nTitle: %s\nSummary: %s\n\n", d.SourceURL, d.Title, d.RawSummary))
	}

	// 调用 LLM（JSON 模式）
	resp, err := a.llm.Chat(analystPrompt, text.String(), true)
	if err != nil {
		resp = a.llm.Simulate("analyst", text.String())
	}

	// 解析 JSON，带重试
	var insights AnalyzedInsights
	for attempt := 0; attempt < 2; attempt++ {
		clean := extractJSON(resp)
		if err := json.Unmarshal([]byte(clean), &insights); err == nil {
			// 校验必填字段
			if len(insights.KeyTrends) > 0 && len(insights.DataPoints) > 0 {
				return &insights, nil
			}
		}
		// 重试
				short := text.String()
		if len(short) > 2000 {
			short = short[:2000]
		}
		resp, err = a.llm.Chat(analystPrompt, "请严格遵守JSON格式重新输出。原始数据:\n"+short, true)
		if err != nil {
			break
		}
	}

	// 最终 fallback
	return &AnalyzedInsights{
		KeyTrends:  []string{"数据解析失败，请检查原始数据"},
		DataPoints: []string{"N/A"},
	}, nil
}
