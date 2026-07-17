package main

// ─── 用户初始输入 ──────────────────────────────────────────────
type ResearchRequest struct {
	Topic string `json:"topic"`
	Depth string `json:"depth"` // "basic" | "deep"
}

// ─── Stage 1: Researcher 输出 ──────────────────────────────────
type RawResearchData struct {
	SourceURL  string `json:"sourceUrl"`
	Title      string `json:"title"`
	RawSummary string `json:"rawSummary"`
}

// ─── Stage 2: Analyst 输出 ─────────────────────────────────────
type AnalyzedInsights struct {
	KeyTrends       []string `json:"keyTrends"`
	DataPoints      []string `json:"dataPoints"`
	ConflictingInfo string   `json:"conflictingInfo,omitempty"`
}

// ─── Stage 3: Writer 输出 ──────────────────────────────────────
type FinalReport struct {
	MarkdownContent string `json:"markdownContent"`
	WordCount       int    `json:"wordCount"`
}
