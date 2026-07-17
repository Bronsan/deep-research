package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// ─── Web 搜索工具（DuckDuckGo HTML 搜索） ────────────────────────

func webSearch(query string, maxResults int) ([]SearchResult, error) {
	client := &http.Client{Timeout: 15 * time.Second}

	searchURL := fmt.Sprintf("https://html.duckduckgo.com/html/?q=%s", url.QueryEscape(query))
	req, _ := http.NewRequest("GET", searchURL, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	html := string(body)

	// 提取搜索结果链接和标题
	linkRe := regexp.MustCompile(`class="result__a"[^>]*href="([^"]+)"[^>]*>([^<]+)<`)
	matches := linkRe.FindAllStringSubmatch(html, -1)

	var results []SearchResult
	for i, m := range matches {
		if i >= maxResults {
			break
		}
		if len(m) >= 3 {
			url := strings.TrimSpace(m[1])
			title := strings.TrimSpace(stripHTML(m[2]))
			if !strings.HasPrefix(url, "http") {
				continue
			}
			results = append(results, SearchResult{URL: url, Title: title})
		}
	}
	return results, nil
}

type SearchResult struct {
	URL   string
	Title string
}

// ─── 网页内容提取 ────────────────────────────────────────────────

func fetchContent(pageURL string) (string, error) {
	client := &http.Client{Timeout: 15 * time.Second}
	req, _ := http.NewRequest("GET", pageURL, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("fetch failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	html := string(body)

	// 移除 script 和 style
	re := regexp.MustCompile(`(?s)<(script|style)[^>]*>.*?</(script|style)>`)
	html = re.ReplaceAllString(html, "")

	// 去除 HTML 标签
	re = regexp.MustCompile(`<[^>]+>`)
	text := re.ReplaceAllString(html, " ")

	// 清理空白
	text = regexp.MustCompile(`\s+`).ReplaceAllString(text, " ")
	text = strings.TrimSpace(text)

	// 截取前 3000 字符
	runes := []rune(text)
	if len(runes) > 3000 {
		text = string(runes[:3000]) + "..."
	}
	return text, nil
}

func stripHTML(s string) string {
	re := regexp.MustCompile(`<[^>]+>`)
	return strings.TrimSpace(re.ReplaceAllString(s, ""))
}

// ─── 模拟搜索（无网络时使用） ────────────────────────────────────

func simulateSearch(topic string) []SearchResult {
	return []SearchResult{
		{URL: fmt.Sprintf("https://news.ycombinator.com/item?id=1"), Title: topic + " - Latest Trends 2026"},
		{URL: fmt.Sprintf("https://arxiv.org/abs/2601.00001"), Title: "Recent Advances in " + topic},
		{URL: fmt.Sprintf("https://github.com/topics/%s", strings.ReplaceAll(topic, " ", "-")), Title: topic + " Open Source Projects"},
	}
}

func simulateFetch(url string) string {
	return fmt.Sprintf("This page discusses the topic of AI research. Key findings: Large models continue to scale, reaching trillion-parameter levels. Multi-modal capabilities are becoming standard. The GPU market is expected to reach $80 billion by 2026. NVIDIA maintains 80%% market share. Chinese GPU companies have seen 200%% market cap growth. Multi-agent orchestration systems using MCP protocols are gaining adoption in industry.")
}
