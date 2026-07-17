package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// ─── 主管线 Orchestrator ────────────────────────────────────────

func main() {
	fmt.Println("╔══════════════════════════════════════╗")
	fmt.Println("║  🤖 AI Deep Research Pipeline v1.0 ║")
	fmt.Println("╚══════════════════════════════════════╝")
	fmt.Println()

	// 加载环境变量（从 .env）
	// 使用简化的 env loader
	loadEnv()

	// 初始化 LLM 客户端
	llm := NewLLMClient()
	if llm.apiKey == "" {
		fmt.Println("💡 提示: 未设置 OPENAI_API_KEY，将使用模拟数据运行 Demo")
		fmt.Println()
	}

	// 获取用户输入
	topic := "AI Agent 多智能体协作系统"
	depth := "deep"
	if len(os.Args) > 1 {
		topic = os.Args[1]
	}
	if len(os.Args) > 2 && os.Args[2] == "basic" {
		depth = "basic"
	}

	fmt.Printf("📋 调研主题: %s\n", topic)
	fmt.Printf("📊 深度: %s\n\n", depth)

	// ═══════════════════════════════════════════════════════════
	// Stage 1: Researcher
	// ═══════════════════════════════════════════════════════════
	fmt.Println("[⚙️  Stage 1: ResearcherAgent — 搜索并收集信息...]")
	fmt.Println()

	researcher := NewResearcherAgent(llm)
	rawData, err := researcher.Research(topic, depth)
	if err != nil {
		fmt.Printf("❌ Researcher 失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✅ 收集到 %d 条原始数据\n\n", len(rawData))
	for i, d := range rawData {
		fmt.Printf("  [%d] %s\n", i+1, d.Title)
	}
	fmt.Println()

	// ═══════════════════════════════════════════════════════════
	// Stage 2: Analyst
	// ═══════════════════════════════════════════════════════════
	fmt.Println("[⚙️  Stage 2: AnalystAgent — 清洗数据并提取洞察...]")
	fmt.Println()

	analyst := NewAnalystAgent(llm)
	insights, err := analyst.Analyze(rawData)
	if err != nil {
		fmt.Printf("❌ Analyst 失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✅ 关键趋势: %d 条\n", len(insights.KeyTrends))
	fmt.Printf("✅ 数据点: %d 条\n", len(insights.DataPoints))
	if insights.ConflictingInfo != "" {
		fmt.Printf("⚠️  矛盾信息: %s\n", insights.ConflictingInfo)
	}
	fmt.Println()

	// ═══════════════════════════════════════════════════════════
	// Stage 3: Writer
	// ═══════════════════════════════════════════════════════════
	fmt.Println("[⚙️  Stage 3: WriterAgent — 撰写最终报告...]")
	fmt.Println()

	writer := NewWriterAgent(llm)
	report, err := writer.Write(topic, insights)
	if err != nil {
		fmt.Printf("❌ Writer 失败: %v\n", err)
		os.Exit(1)
	}

	// 保存
	if err := saveReport(report.MarkdownContent); err != nil {
		fmt.Printf("❌ 保存失败: %v\n", err)
	}

	// 输出摘要
	fmt.Println()
	fmt.Println("═══════════════════════════════════════")
	fmt.Println("📄 报告预览:")
	fmt.Println("═══════════════════════════════════════")
	fmt.Println()
	// 只打印前 500 字符
	preview := report.MarkdownContent
	if len(preview) > 500 {
		preview = preview[:500] + "...\n(完整内容见 ./output/report.md)"
	}
	fmt.Println(preview)
	fmt.Println()
	fmt.Printf("═══════════════════════════════════════\n")
	fmt.Printf("✅ 全流程完成! 输出: ./output/report.md (%d字)\n", report.WordCount)
	fmt.Printf("═══════════════════════════════════════\n")
}

// ─── JSON 清洗工具 ──────────────────────────────────────────────

func extractJSON(raw string) string {
	s := strings.TrimSpace(raw)
	// 去除可能的 markdown 代码块标记
	for _, marker := range []string{"```json", "```"} {
		s = strings.ReplaceAll(s, marker, "")
	}
	// 找到第一个 { 到最后一个 }
	start := strings.Index(s, "{")
	lastBrace := strings.LastIndex(s, "]")
	if lastBrace < 0 {
		lastBrace = strings.LastIndex(s, "}")
	}
	if start >= 0 && lastBrace > start {
		s = s[start : lastBrace+1]
	}
	return strings.TrimSpace(s)
}

// ─── 简易 .env 加载 ─────────────────────────────────────────────

func loadEnv() {
	data, err := os.ReadFile(".env")
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			val := strings.TrimSpace(parts[1])
			if os.Getenv(key) == "" {
				os.Setenv(key, val)
			}
		}
	}
}

// ─── min helper ─────────────────────────────────────────────────

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// 确保 encoding/json 被使用
var _ = json.Marshal
