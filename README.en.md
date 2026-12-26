<div align="center">

<img src="./docs/logo.png" width="220" alt="StockFinLens Logo">

# StockFinLens (Financial Report Lens)

**An open-source desktop financial report analysis tool for A-share and Hong Kong stock investors**

Understand a company's financial health faster through report teardowns, risk profiling, peer comparison, and full calculation traceability. It also ships with an **AI Research Assistant** that generates structured research reports with cited sources.

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/badge/Go-%3E%3D%201.25.0-blue)](https://golang.org)
[![Stars](https://img.shields.io/github/stars/liusaipu/stockfinlens?style=social)](https://github.com/liusaipu/stockfinlens/stargazers)

[简体中文](./README.md) · [繁體中文](./README.zh-TW.md) · **English** · [日本語](./README.ja.md)

**Platforms: macOS 11+, Windows 10/11**

[⬇️ Download the latest release](https://github.com/liusaipu/stockfinlens/releases/latest) · [Report an issue](https://github.com/liusaipu/stockfinlens/issues/new/choose) · [Contribute](./CONTRIBUTING.md)

![screenshot-dark](docs/screenshots/main-dark-v1.8.1.png)

![AI Research Assistant](docs/screenshots/ai-research.png)

</div>

---

## 🔍 What is this?

An open-source financial report analysis tool designed for **A-share / Hong Kong stock** investors.

Just as an optical lens magnifies structures invisible to the naked eye, **StockFinLens** helps you see through lengthy financial statements to reveal a company's real operating condition, hidden risks, and intrinsic value.

> ⚠️ **Disclaimer**: This tool is for learning and research purposes only and does not constitute investment advice. Markets carry risk; invest with caution.

---

## ✨ Core Capabilities

### 🔬 Financial Report Teardown

Break down a company's financial health layer by layer, from audit opinions to dividend policy:

| Dimension | What it reveals |
| -------- | -------------------- |
| **Audit layer** | Audit opinion type, non-standard items, accounting policy changes |
| **Asset quality** | Accounts receivable aging, inventory turnover, goodwill impairment risk |
| **Solvency** | Current/quick ratio, debt-to-asset ratio, interest coverage |
| **Profitability** | Gross margin trend, net margin stability, ROE DuPont decomposition |
| **Cash flow** | Operating cash flow quality, free cash flow, cash content of earnings |
| **Growth** | Revenue growth sustainability, earnings growth quality |

### ⚠️ A-Score Risk Heatmap (A-share exclusive)

A 6-dimension risk score built for A-shares, quantifying corporate "health" on a 0-100 scale:

```
A-Score = Fraud layer (60%) + Bankruptcy risk layer (20%) + Non-financial signals layer (20%)
        = M-Score + cash flow divergence + receivables anomalies + gross margin volatility
        + Altman Z-Score + share pledging / regulatory inquiries / insider selling signals
```

- 🔴 **>70**: High risk — stay away
- 🟡 **40-70**: Medium risk — keep monitoring
- 🟢 **<40**: Low risk — relatively healthy

### 📡 Industry Comparison Radar

Benchmark 7 key financial metrics against industry averages in real time, with 🔴🟡🟢 color blocks highlighting anomalies:

- ROE, gross margin, revenue growth vs industry averages
- Anomaly detection for receivables share, inventory turnover, cash content, and leverage
- Automatically falls back to whole-market data to supplement industry baselines when local samples are insufficient

### 🎯 Comparable Company Analysis

Add 3-5 peers and automatically generate:

- Industry average / max / min comparison
- Percentile ranking visualization
- Multi-year trend tracking
- Weighted scoring and ranking across 7 dimensions (ROE 25%, gross margin 20%, A-Score 10%, etc.)

### 🔍 Calculation Traceability

Click any metric to expand it layer by layer:

- Original data source (which statement, which line item)
- The formula used (standard financial formulas supported)
- Intermediate calculation steps (no black boxes)

### 📊 Diff Against Last Analysis (Diff)

Re-analyzing the same stock automatically produces a diff:

- Score trend changes (financial health, A-Score up/down)
- Risk status tracking: newly added / resolved / ongoing
- Highlighted magnitude of change for key metrics

### 📈 TTM Rolling Analysis

Go beyond annual report timeliness with trailing-twelve-month tracking:

- **Quarterly rolling alerts**: detect QoQ and YoY changes in revenue, net profit, and gross margin
- **TTM view**: rolling assessment across operating scale, profitability, and cash flow quality
- Automatically sums the last 4 quarters; flags "incomplete TTM data" when there aren't enough

### 💰 Capital Flow Tracking

Track institutional money movement and read market positioning signals:

- Daily capital flow detail for the last 1-20 days (super-large / large / medium / small orders)
- Institutional behavior classification: sustained inflow, wait-and-see, outflow, retail taking over
- Multi-source merging: StockFinLens historical data + Eastmoney real-time intraday data

### 🔥 Market Hot Sectors

Track A-share concept sector heat in real time and catch market themes early:

- Top 20 trending concepts (turnover, net institutional inflow, composite score)
- One-click quick analysis of constituent stocks (fundamentals / liquidity / sentiment / theme relevance in a four-panel view)
- Hot sectors are fully isolated from your watchlist

### 📁 Watchlist Groups

Supports flat and grouped views; each stock belongs to exactly one group:

- Right-click a stock and "Move to group" to relocate it — it is automatically removed from its previous group
- Drag-and-drop sorting within a group; dragging across groups moves the stock directly
- One-click group creation from a concept/theme: related stocks are filed into the new group and old memberships are cleaned up

### 📉 Technical Patterns & Trading Activity

Dual confirmation from technicals and money flow:

- **Linked charts**: candlesticks + turnover rate + MACD + RSI + Bollinger Bands, five charts in sync
- **Custom periods & moving averages**: one-click switching between intraday / daily / weekly / monthly; 1-6 fully configurable moving averages (period 1-250 days), preferences persist across sessions
- **Intraday chart**: current/last trading day minute chart (average price line + up/down colored volume bars) with automatic in-session refresh; Eastmoney/Tencent dual-source failover
- **Pattern recognition**: W-bottom/M-top, moving average alignment, Bollinger Band breakouts
- **Trading activity score**: 0-100, based on turnover, volume, volatility, persistence, and intraday time structure

### 💎 RIM (Residual Income Model) Valuation

A strict multi-period residual income model to estimate intrinsic value:

- 8-step process: roll forward BPS year by year, compute residual income (RE), discount and sum
- CAPM-based cost of equity (risk-free rate + Beta × market risk premium)
- Pessimistic / base / optimistic scenarios, each with a concrete intrinsic value and investment suggestion
- Manually adjust parameters and recalculate in real time


### 🤖 ML-Powered Prediction

Local ONNX inference with three engines — no network required:

- **Sentiment Engine** (Engine A): sentiment analysis fusing report text with price/volume data
- **Financial Engine** (Engine B): BiLSTM-based financial time-series trend prediction
- **Risk Engine** (Engine D): LightGBM early-warning risk detection
- Predictions carry high/medium/low confidence labels

### 🧠 AI Research Assistant

Generate a structured research report in one click, covering **fundamentals, industry conditions, market sentiment, and risk events**:

- **Web search**: multi-dimensional queries via Tavily, with automatic filtering of low-quality domains
- **LLM synthesis**: supports Kimi / DeepSeek and other OpenAI-compatible APIs, producing structured reports with conclusions and cited sources
- **Configurable parameters**: model, Base URL, temperature, search depth, result count, recency window, output language, and more
- **Local cache**: search results and reports are cached per stock symbol for 6 hours by default to avoid duplicate calls
- **Source traceability**: every conclusion expands to show the original web source and citation links

![AI Research Assistant](docs/screenshots/ai-research.png)

Config file location: `~/.config/stock-analyzer/ai_config.json`

#### AI Research Setup Guide

On first use, configure an **LLM** under **Settings → AI Research**. **Web search (Tavily) is optional**: without a Tavily key, AI Research runs in offline mode — it skips web search and generates the report from locally downloaded financial and market data (the report is prominently marked "no web search performed" at the top). Configuration takes effect immediately; once "Test Connection" passes, click "AI Research" on any stock page to generate a report.

**1. Configure Tavily web search (optional)**

Tavily is a search engine built for AI applications, used to fetch stock-related public news, announcements, research reports, and social sentiment. Reports can still be generated offline without it.

- Sign up at [tavily.com](https://tavily.com) (the free tier is usually enough for personal use)
- Open the **API Keys** page in the Dashboard and click **Create API Key** (keys typically look like `tvly-...`)
- Paste the key into the **Tavily API Key** field; up to 5 keys are supported (separated by commas, newlines, or spaces) and are rotated automatically when quota runs out
- Search depth defaults to `basic` (`advanced` is higher quality but costs about 10× as much, so it can easily exceed the free tier); default result count is 20 per query, and the default recency window is 180 days

**2. Configure the LLM**

The app supports three OpenAI-compatible providers: DeepSeek, Kimi (Moonshot AI Open Platform), and Kimi Code.

- **DeepSeek (recommended)**
  - Sign up and top up at [platform.deepseek.com](https://platform.deepseek.com)
  - Create a key on the **API Keys** page
  - Keep the default Base URL `https://api.deepseek.com/v1`
  - Recommended models: `deepseek-v4-pro` (higher quality) or `deepseek-v4-flash` (faster and cheaper)
- **Kimi (Moonshot)**
  - Sign up at [platform.moonshot.cn](https://platform.moonshot.cn) and create an API key
  - Keep the default Base URL `https://api.moonshot.cn/v1`
  - Recommended models: `kimi-k2.6` or `kimi-k2.5`
- **Kimi Code**
  - Apply for an API key at [kimi.com/code](https://kimi.com/code)
  - Keep the default Base URL `https://api.kimi.com/coding/v1`
  - Recommended model: `kimi-k2.6`

After entering your API key, click the **Refresh Models** button next to **Model Name** — the app calls the provider's `/models` endpoint to fetch the latest models available to your account; if that fails, the dropdown falls back to the built-in recommendations. Then click **Test Connection**; once it succeeds, you're ready to go.

> 💡 **Cost tips**: research report JSON is long, so keep `max_tokens` at 4096 or above (default 8192). Tavily's free quota is limited — consider preparing several backup keys.

---

## 🚀 Get Started in 5 Minutes

### Download and run

Grab the installer for your platform from [Releases](https://github.com/liusaipu/stockfinlens/releases/latest):

| Platform | File | System requirements |
| ------- | ------------------------------------- | ------------- |
| macOS   | `stockfinlens-macos-universal-v*.dmg` | macOS 11+     |
| Windows | `stockfinlens-windows-amd64-v*.zip`   | Windows 10/11 |

### Prerequisites

Python-powered features such as data downloading require Python 3.10+; local ML prediction additionally needs the dependencies below. The AI Research Assistant requires configuring Tavily and an LLM under "Settings → AI Research" — see the setup guide above.

```bash
# Install dependencies for local ML prediction
pip install onnxruntime scikit-learn numpy

# (Optional) Install akshare for full functionality
pip install akshare
```

> **⚠️ Note for Windows users**
>
> Use the official installer from [python.org](https://www.python.org/downloads/). The Microsoft Store version of Python is **not recommended**.
>
> The Windows Store Python is a redirector/shim. When the app auto-installs dependencies through it, you may hit `exit status 9009` (pip module not found), which breaks ML prediction and other Python-related features. If you already have the Store version, uninstall it and reinstall from python.org (check "Add Python to PATH" during installation).
>

### Launch and use

1. Add stocks to your watchlist (pinyin initial search supported — e.g. typing "mt" matches "茅台/Moutai")
2. Download financial report data (automatically fetched and cross-validated across multiple sources)
3. Click "Financial Report Lens" to generate a deep analysis report
4. Browse the report in the right panel and use the search box to jump to the metrics you care about

---

## 📸 Screenshots

![Financial Report Lens report browsing demo](docs/screenshots/demo.gif)

*Report browsing demo: A-Score risk profile, multi-dimensional scoring, composite rating, and more.*

📄 Curious what a report looks like? [See a real generated sample report (Will Semiconductor 603501.SH)](docs/samples/sample-report-603501.md) — full output including the A-Score risk profile, calculation traceability, peer comparison, and RIM valuation.

| Dark mode - main window | Light mode - report view |
|:---------------------------------------:|:-------------------------------------------:|
| ![dark](docs/screenshots/dark-main.png) | ![light](docs/screenshots/light-report.png) |

| Candlestick charts | A-Score risk profile |
|:------------------------------------:|:--------------------------------------:|
| ![kline](docs/screenshots/kline.png) | ![ascore](docs/screenshots/ascore.png) |

---

## 🛠️ Build from Source

### Requirements

- Go >= 1.25.0
- Node.js >= 18  
- Python 3.10+
- Wails CLI >= v2.12

```bash
# Install Wails
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# Clone the project
git clone https://github.com/liusaipu/stockfinlens.git
cd stockfinlens

# Install frontend dependencies
cd frontend && npm install && cd ..

# Development mode (hot reload)
wails dev

# Production build
wails build
```

See [BUILD.md](./docs/BUILD.md) for the detailed build guide.

---

## 📊 Architecture

| Layer | Tech stack | Core responsibilities |
|------|--------|----------|
| **Frontend** | React + TypeScript + Vite | Candlestick lens · report display · report rendering · interactive settings panels |
| **Wails binding layer** | Go + Wails v2 | Local storage · data validation · analysis orchestration · report generation |
| **Analysis engine** | Go | Financial report teardown · A-Score scoring · RIM valuation · comparable company analysis |
| **ML inference layer** | Python + ONNX Runtime | Sentiment engine · financial engine · risk engine (fully local inference, no network) |
| **Data sources** | Multi-source aggregation | Cross-validated public data sources · CSV/Excel import · optional paid data source enhancement |

---

## 📝 Data Notes

**Local storage path**: `~/.config/stock-analyzer/`

- `watchlist.json`: watchlist (up to 100 stocks)
- `watchlist_groups.json`: watchlist groups (each stock belongs to exactly one group)
- `comparables.json`: comparable company configuration
- `ai_config.json`: AI Research configuration (LLM + Tavily)
- `data/{symbol}/`: the currently active financial report JSON
- `data/{symbol}/history/`: historical archives (last 3 batches kept, rollback supported)
- `reports/{symbol}/`: generated Markdown analysis reports

### Multi-source cross-validation

Financial data is obtained through **multi-source aggregation and cross-validation**. The system automatically compares statements from different channels; when a field is missing or deviates in one source, it attempts to fill in or correct it from a backup source, ensuring the completeness and reliability of the raw data.

### StockFinLens data source (optional enhancement)

Some in-depth data is fetched and maintained by the developer via **paid data APIs**. In the rare case that a stock's data is unavailable or fields are missing, you can enable authorization in the app under **Settings → Data → StockFinLens Data Source**, or contact the developer for help adding support for that stock (authorization codes can be requested via [GitHub Issues](https://github.com/liusaipu/stockfinlens/issues)).

---

## 🗺️ Roadmap

### Done

- [x] Financial report teardown engine (including quarterly/TTM rolling data)
- [x] A-Score risk heatmap (6-dimension risk scoring)
- [x] Industry comparison radar (7 metrics vs industry averages)
- [x] Comparable company analysis (with smart recommendations)
- [x] Calculation traceability (CalcTrace)
- [x] Diff against last analysis (Diff)
- [x] Real-time quotes and candlestick charts (5 linked charts)
- [x] Capital flow analysis
- [x] Market hot sectors and quick analysis
- [x] Technical pattern recognition and trading activity score
- [x] RIM (residual income model) valuation
- [x] Local three-engine ML inference (ONNX)
- [x] AI Research Assistant (Tavily web search + Kimi/DeepSeek LLMs)
- [x] Automatic Python dependency detection and one-click install
- [x] Automatic data source failover and quality repair
- [x] Auto-update (GitHub Release detection)

### Planned

- [ ] AI financial report Q&A (LLM)
- [ ] iOS app (SwiftUI)

---

## 🤝 Contributing

Issues and PRs are welcome! Please read [CONTRIBUTING.md](./CONTRIBUTING.md) to learn how to get involved.

Special thanks to:

- [Wails](https://wails.io/) — cross-platform desktop framework
- [Apache ECharts](https://echarts.apache.org/) — candlestick chart rendering
- [akshare](https://akshare.xyz/) — A-share data API

---

## 📄 License

[MIT License](./LICENSE) © 2026 liusaipu

---

<div align="center">

If **StockFinLens** helped you see the truth behind the financial reports, please ⭐ **Star** the project!

[Report a bug](https://github.com/liusaipu/stockfinlens/issues) · [Suggest a feature](https://github.com/liusaipu/stockfinlens/issues) · [Download the latest release](https://github.com/liusaipu/stockfinlens/releases)

</div>
