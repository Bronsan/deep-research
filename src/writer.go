package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

// ─── Stage 3: WriterAgent ───────────────────────────────────────

const writerPrompt = `你是一名资深的财经/科技主笔。你的任务是将数据分析师提取的核心洞察，转化为一篇结构严谨、排版精美的 Markdown 报告。

报告必须包含以下四个模块：
1. ## 核心摘要
2. ## 趋势分析
3. ## 数据支撑（使用表格格式 | 指标 | 数据 | 来源 |）
4. ## 矛盾分析

在整个报告中必须使用 **加粗** 标记关键数据，以及使用 ## 二级标题分隔各模块。`

type WriterAgent struct {
	llm *LLMClient
}

func NewWriterAgent(llm *LLMClient) *WriterAgent {
	return &WriterAgent{llm: llm}
}

func (a *WriterAgent) Write(topic string, insights *AnalyzedInsights) (*FinalReport, error) {
	// 构建 Prompt
	trends := strings.Join(insights.KeyTrends, "\n- ")
	datas := strings.Join(insights.DataPoints, "\n- ")
	conflict := insights.ConflictingInfo
	if conflict == "" {
		conflict = "未发现明显矛盾"
	}

	userMsg := fmt.Sprintf(`主题: %s

关键趋势:
- %s

核心数据:
- %s

矛盾信息: %s

请生成一篇完整的 Markdown 报告。`, topic, trends, datas, conflict)

	var finalContent string
	for attempt := 0; attempt < 2; attempt++ {
		resp, err := a.llm.Chat(writerPrompt, userMsg, false)
		if err != nil {
			resp = a.llm.Simulate("writer", topic)
		}
		finalContent = resp

		// Rule-based 检查：必须包含 ## 和 **
		if hasStructureCheck(finalContent) {
			break
		}
		// 不通过 → 要求重写
		userMsg = fmt.Sprintf("上一份报告格式不符合要求：缺少 ## 二级标题或 ** 加粗语法。请严格按照格式重新生成。主题: %s", topic)
	}

	wordCount := len([]rune(finalContent))
	return &FinalReport{
		MarkdownContent: finalContent,
		WordCount:       wordCount,
	}, nil
}

// ─── Rule-based 结构检查 ────────────────────────────────────────

func hasStructureCheck(md string) bool {
	hasH2, _ := regexp.MatchString(`^##\s`, md)
	hasBold, _ := regexp.MatchString(`\*\*.*?\*\*`, md)
	if !hasH2 || !hasBold {
		fmt.Println("[WriterAgent] ⚠️ 结构检查不通过：缺少 ## 或 **，正在重写...")
		return false
	}
	return true
}

// ─── 文件 I/O ──────────────────────────────────────────────────

func saveReport(markdown string) error {
	os.MkdirAll("./output", 0755)
	path := "./output/report.md"
	if err := os.WriteFile(path, []byte(markdown), 0644); err != nil {
		return fmt.Errorf("保存报告失败: %w", err)
	}
	fmt.Printf("[📄 WriterAgent] 报告已保存到 %s (%d 字)\n", path, len([]rune(markdown)))
	return nil
}
