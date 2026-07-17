<p align="center">
  <img width="80" alt="Deep Research Pipeline" src="https://img.shields.io/badge/AI-Research-blue?style=for-the-badge&logo=googlescholar&logoColor=white">
</p>

<h1 align="center">🔬 Deep Research Pipeline</h1>

<p align="center">
  <b>AI 驱动的多智能体自动化深度调研系统</b>
  <br/>
  纯 Go 实现 · 零框架依赖 · 三阶段流水线
</p>

<p align="center">
  <a href="#-快速开始"><img alt="Go" src="https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go&logoColor=white"></a>
  <a href="LICENSE"><img alt="License" src="https://img.shields.io/badge/license-MIT-green"></a>
  <a href="https://github.com/Bronsan/deep-research"><img alt="Stars" src="https://img.shields.io/github/stars/Bronsan/deep-research?style=social"></a>
</p>

---

## ✨ 设计哲学

> 抛弃 LangChain 式的框架地狱，回归 Engineers 的本质 —— **定义数据结构，编写原生代码**。

每一项核心技术决策都遵循一个简单的原则：

```
类型定义 → Agent 实现 → 工具绑定 → 流水线编排
    ↑_________________________________|
        所有环节解耦，可独立替换
```

这不是又一个大模型套壳项目。这是一个**结构清晰、类型安全、可直接落地**的 AI Agent 工程实践。

---

## 🏗️ 架构总览

```
                    用户输入 (topic)
                         │
                ┌────────▼────────┐
                │   Orchestrator  │  主编排器
                └────────┬────────┘
                         │
     ┌───────────────────┼───────────────────┐
     │                   │                   │
     ▼                   ▼                   ▼
┌─────────┐      ┌─────────────┐      ┌──────────┐
│ Stage 1 │      │   Stage 2   │      │  Stage 3 │
│Researcher│ ────▶│  Analyst    │ ────▶│  Writer  │
└────┬────┘      └──────┬──────┘      └────┬─────┘
     │                  │                  │
[DuckDuckGo]    [JSON Mode LLM]    [Rule-based Check]
[Web Fetch  ]    [Retry on Fail]   [Markdown Output]

     ▼                  ▼                  ▼
RawResearchData[]   AnalyzedInsights    FinalReport
                                          │
                                    ./output/report.md
```

### 为什么是三阶段？

| 阶段 | Agent | 输入 | 输出 | 核心能力 |
|------|-------|------|------|---------|
| 1 | **ResearcherAgent** | 主题字符串 | `RawResearchData[]` | 搜索 + 抓取 + 去重 |
| 2 | **AnalystAgent** | 原始数据 JSON | `AnalyzedInsights` | JSON 强制输出 + 重试 |
| 3 | **WriterAgent** | 分析洞察 | `FinalReport` | 模板化 + Rule-based 自检 |

每个阶段**独立运行、独立测试、独立替换**。你可以在 Stage 2 换用 Claude，Stage 3 换用 Gemini，互不影响。

---

## 📦 快速开始

### 前置要求

- **Go 1.21+**
- （可选）OpenAI API Key — 不配置也能跑 Demo 模式

### 安装与运行

```bash
# 克隆
git clone https://github.com/Bronsan/deep-research.git
cd deep-research

# 编译
cd src && go build -o ../deep-research.exe .

# 运行 Demo（无 API Key）
../deep-research.exe "AI Agent 多智能体协作" deep

# 配置 API Key 解锁真实搜索
cp .env.example .env
# 编辑 .env 填入: OPENAI_API_KEY=sk-xxxxx
```

### 输出示例

```
╔══════════════════════════════════════╗
║  🤖 AI Deep Research Pipeline v1.0 ║
╚══════════════════════════════════════╝

📋 调研主题: AI Agent 多智能体协作
📊 深度: deep

[⚙️  Stage 1: ResearcherAgent — 搜索并收集信息...]
✅ 收集到 3 条原始数据

[⚙️  Stage 2: AnalystAgent — 清洗数据并提取洞察...]
✅ 关键趋势: 5 条 | 数据点: 4 条

[⚙️  Stage 3: WriterAgent — 撰写最终报告...]
✅ 报告已保存: ./output/report.md (484 字)
```

---

## 📂 项目结构

```
deep-research/
├── docs/index.html        ← 静态介绍网站（GitHub Pages）
├── output/report.md        ← 生成的研究报告
├── .env.example            ← 环境变量模板
├── go.mod                  ← Go 模块
└── src/
    ├── main.go             ← 主编排器 (Orchestrator)
    ├── types.go            ← 类型定义 (Interfaces)
    ├── llm.go              ← LLM 客户端 + 模拟模式
    ├── researcher.go       ← Stage 1: ResearcherAgent
    ├── analyst.go          ← Stage 2: AnalystAgent
    ├── writer.go           ← Stage 3: WriterAgent
    └── tools.go            ← Skills: 搜索 + 抓取
```

---

## 🧠 核心实现细节

### 1. 类型安全链

每一个 Agent 的输入输出都通过严格的结构体定义：

```go
// Stage 1 输出
type RawResearchData struct {
    SourceURL  string `json:"sourceUrl"`
    Title      string `json:"title"`
    RawSummary string `json:"rawSummary"`
}

// Stage 2 输出
type AnalyzedInsights struct {
    KeyTrends       []string `json:"keyTrends"`
    DataPoints      []string `json:"dataPoints"`
    ConflictingInfo string   `json:"conflictingInfo,omitempty"`
}

// Stage 3 输出
type FinalReport struct {
    MarkdownContent string `json:"markdownContent"`
    WordCount       int    `json:"wordCount"`
}
```

### 2. 自动降级系统

```
    ┌─ 有 API Key? ──▶ 调用 OpenAI / Claude / DeepSeek
    │
    └─ 无 API Key ──▶ 内置模拟模式，返回高质量 Demo 数据
         │
         └─ webSearch 失败? ──▶ simulateSearch()
         └─ fetchContent 失败? ──▶ simulateFetch()
```

### 3. JSON 强制输出 + 重试

AnalystAgent 使用 `response_format: json_object` 强制 LLM 输出结构化 JSON。如果解析失败，自动重试一次：

```go
for attempt := 0; attempt < 2; attempt++ {
    if err := json.Unmarshal([]byte(clean), &insights); err == nil {
        if len(insights.KeyTrends) > 0 && len(insights.DataPoints) > 0 {
            return &insights, nil
        }
    }
    // 重试
}
```

### 4. Rule-based 报告自检

WriterAgent 生成报告后，代码层检查格式规范：

```go
func hasStructureCheck(md string) bool {
    hasH2  := regexp.MustCompile(`^##\s`).MatchString(md)
    hasBold := regexp.MustCompile(`\*\*.*?\*\*`).MatchString(md)
    return hasH2 && hasBold  // 两个都必须有
}
```

不通过 → 自动要求 LLM 重写。

---

## 🛠️ 技能 (Skills)

| 技能 | 文件 | 功能 |
|------|------|------|
| `webSearch` | `tools.go` | DuckDuckGo HTML 搜索 |
| `fetchContent` | `tools.go` | 网页正文提取（去标签+截取） |
| `simulateSearch` | `tools.go` | 离线模拟搜索 |
| `simulateFetch` | `tools.go` | 离线模拟抓取 |

---

## 🎨 设计亮点

| 特性 | 说明 |
|------|------|
| **零框架** | 不依赖 LangChain/LangGraph，全部原生 Go 标准库 |
| **类型安全** | 每个 Agent 的 I/O 都有严格 struct 定义 |
| **降级策略** | 网络失败时自动切换模拟数据，确保流程完整 |
| **JSON 校验** | Stage 2 强制 LLM 输出 JSON + 自动重试 |
| **格式自检** | Stage 3 写完后自动检查 ## 和 ** 是否存在 |
| **单文件输出** | 一键生成 Markdown 报告到 `output/report.md` |

---

## 🚀 平台

- **Windows** — `go build` 直接出 `.exe`
- **macOS / Linux** — `go build -o deep-research`

---

## 📄 License

MIT

---

<p align="center">
  <sub>Built with ❤️ by <a href="https://github.com/Bronsan">Bronsan</a></sub>
</p>
