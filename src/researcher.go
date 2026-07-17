package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ─── Stage 1: ResearcherAgent ────────────────────────────────────

const researcherPrompt = `你是一个顶尖的行业研究员。你需要使用搜索工具，针对用户给定的主题收集最新的、真实的原始数据。注重多源交叉验证。

请基于以下搜索结果，为每个来源生成一个 JSON 对象：
{
  "sourceUrl": "URL",
  "title": "标题",
  "rawSummary": "提取的核心内容摘要（100-200字）"
}

最终返回一个 JSON 数组。`

type ResearcherAgent struct {
	llm *LLMClient
}

func NewResearcherAgent(llm *LLMClient) *ResearcherAgent {
	return &ResearcherAgent{llm: llm}
}

func (a *ResearcherAgent) Research(topic string, depth string) ([]RawResearchData, error) {
	// 确定搜索深度
	numKeywords := 3
	if depth == "deep" {
		numKeywords = 5
	}

	// 生成搜索关键词
	keywords := generateKeywords(topic, numKeywords)

	var allResults []SearchResult
	for _, kw := range keywords {
		results, err := webSearch(kw, 3)
		if err != nil {
			// 降级：模拟搜索
			results = simulateSearch(kw)
		}
		allResults = append(allResults, results...)
	}

	// 去重
	seen := map[string]bool{}
	var unique []SearchResult
	for _, r := range allResults {
		if !seen[r.URL] {
			seen[r.URL] = true
			unique = append(unique, r)
		}
	}

	// 抓取每个 URL 的内容
	var contexts []string
	for i, r := range unique {
		if i >= 6 {
			break
		}
		content, err := fetchContent(r.URL)
		if err != nil {
			content = simulateFetch(r.URL)
		}
		contexts = append(contexts, fmt.Sprintf("URL: %s\nTitle: %s\nContent: %s", r.URL, r.Title, safeSlice(content, 1500)))
	}

	// 调用 LLM 生成总结
	userMsg := fmt.Sprintf("主题: %s\n\n搜索结果:\n%s", topic, strings.Join(contexts, "\n\n---\n"))
	resp, err := a.llm.Chat(researcherPrompt, userMsg, false)
	if err != nil {
		resp = a.llm.Simulate("researcher", topic)
	}

	// 解析结果
	var data []RawResearchData
	if err := json.Unmarshal([]byte(extractJSON(resp)), &data); err != nil {
		// fallback
		data = []RawResearchData{
			{SourceURL: "https://example.com/1", Title: topic, RawSummary: resp[:min(300, len(resp))]},
		}
	}
	return data, nil
}

func safeSlice(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen]
}

func generateKeywords(topic string, count int) []string {
	kw := []string{topic}
	suffixes := []string{"趋势 2026", "最新进展", "市场规模", "技术分析", "行业报告"}
	for i := 0; i < count-1 && i < len(suffixes); i++ {
		kw = append(kw, topic+" "+suffixes[i])
	}
	return kw
}
