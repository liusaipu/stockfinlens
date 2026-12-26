<div align="center">

<img src="./docs/logo.png" width="220" alt="StockFinLens Logo">

# 股票財報透鏡 StockFinLens

**面向 A 股與港股投資者的開源桌面財報分析工具**

透過財報拆解、風險畫像、同業比較與計算溯源，幫助你更快理解企業財務狀況。另整合 **AI 投研助手**，可生成帶信源的結構化投研報告。

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/badge/Go-%3E%3D%201.25.0-blue)](https://golang.org)
[![Stars](https://img.shields.io/github/stars/liusaipu/stockfinlens?style=social)](https://github.com/liusaipu/stockfinlens/stargazers)

[简体中文](./README.md) · **繁體中文** · [English](./README.en.md) · [日本語](./README.ja.md)

**適用平台：macOS 11+、Windows 10/11**

[⬇️ 下載最新版](https://github.com/liusaipu/stockfinlens/releases/latest) · [回報問題](https://github.com/liusaipu/stockfinlens/issues/new/choose) · [參與貢獻](./CONTRIBUTING.md)

![screenshot-dark](docs/screenshots/main-dark-v1.8.1.png)

![AI 投研助手](docs/screenshots/ai-research.png)

</div>

---

## 🔍 這是什麼？

一款專為 **A股/港股** 投資者設計的開源財報透視工具。

就像光學透鏡能放大肉眼看不見的細微結構，**股票財報透鏡** 幫你穿透冗長的財務報表，看清企業真實的經營狀況、潛在風險和內在價值。

> ⚠️ **免責聲明**：本工具僅供學習研究使用，不構成投資建議。股市有風險，投資需謹慎。

---

## ✨ 核心透視能力

### 🔬 財報透視分析

從審計意見到分紅政策，逐層拆解企業財務健康度：

| 透視維度     | 看清什麼                 |
| -------- | -------------------- |
| **審計層**  | 審計意見類型、非標事項、會計政策變更   |
| **資產品質** | 應收賬款賬齡、存貨週轉、商譽減值風險   |
| **償債能力** | 流動/速動比率、資產負債率、利息保障倍數 |
| **盈利透視** | 毛利率趨勢、淨利率穩定性、ROE杜邦分解 |
| **現金流**  | 經營現金流品質、自由現金流、現金含量   |
| **成長性**  | 營收成長可持續性、利潤成長品質      |

### ⚠️ A-Score 風險熱力圖（A股特供）

專為A股設計的6維風險評分，0-100分量化企業「健康度」：

```
A-Score = 財務造假層(60%) + 破產風險層(20%) + 非財務訊號層(20%)
        = M-Score + 現金流偏離 + 應收異常 + 毛利率波動
        + Altman Z-Score + 股權質押/監管問詢/減持訊號
```

- 🔴 **>70分**：高風險，建議遠離
- 🟡 **40-70分**：中等風險，需持續監控
- 🟢 **<40分**：低風險，相對健康

### 📡 行業比較雷達

7項關鍵財務指標與行業均值即時對標，用 🔴🟡🟢 色塊直觀展示異常訊號：

- ROE、毛利率、營收成長率 vs 行業均值
- 應收賬款佔比、存貨週轉率、現金含量、資產負債率異常檢測
- 當本地樣本不足時，自動接入全市場 fallback 資料補充行業基準

### 🎯 可比公司聚焦分析

加入3-5家同行業公司，自動生成：

- 行業均值/最高/最低比較
- 排名百分位視覺化
- 多年度趨勢追蹤
- 7維度加權評分排序（ROE 25%、毛利率 20%、A-Score 10%等）

### 🔍 計算溯源放大鏡

點擊任意指標，逐層展開：

- 原始資料來源（哪張表、哪個科目）
- 計算公式（支援標準財務公式）
- 中間計算步驟（拒絕黑箱）

### 📊 與上次分析比較（Diff）

同一支股票再次分析時，自動生成差異比較：

- 評分變化趨勢（財務健康度、A-Score 升降）
- 風險新增/解除/持續狀態追蹤
- 關鍵指標變動幅度高亮展示

### 📈 TTM 滾動資料分析

突破年度報表時效限制，滾動追蹤最近12個月經營表現：

- **季度滾動預警**：檢測營收/淨利潤/毛利率的環比與同比變化
- **TTM 口徑**：經營規模、盈利能力、現金流品質三維度滾動評估
- 自動累加最近4個季度，不足時標註「TTM 口徑不完整」

### 💰 個股資金流向

追蹤主力資金動向，識別市場博弈訊號：

- 近1~20日資金流向明細（超大單/大單/中單/小單）
- 主力行為判斷：持續流入、觀望、流出、散戶接盤
- 多源合併：StockFinLens 歷史資料 + 東方財富即時當日資料

### 🔥 市場熱點板塊

即時追蹤A股概念板塊熱度，捕捉市場風口：

- Top 20 熱門概念即時排行（成交額、主力淨流入、綜合得分）
- 成分股一鍵快速分析（基本面/流動性/輿情/風口關聯四宮格）
- 熱點與自選股完全隔離，互不影響

### 📁 自選股分組

支援平鋪/分組兩種視圖，一支股票唯一歸屬一個分組：

- 右鍵股票「移入分組」可移動到目標分組，同時自動從原分組移出
- 分組內支援拖曳排序，跨組拖曳直接完成移動
- 概念/主題一鍵建組，自動把相關股票歸入新組並清理舊歸屬

### 📉 技術形態與交易活躍度

技術面與資金面雙重驗證：

- **聯動圖表**：K線 + 換手率 + MACD + RSI + 布林帶五圖聯動
- **週期與均線自訂**：分時 / 日線 / 週線 / 月線一鍵切換，1~6 條均線全自由配置（週期 1~250 日），偏好跨工作階段保留
- **分時走勢**：當日/最近交易日分時圖（均價線 + 漲跌色成交量柱），盤中自動重新整理；東財/騰訊雙資料源容災
- **技術形態識別**：W底/M頂、均線排列、布林帶突破
- **交易活躍度評分**：0-100分量化，基於換手率、成交額、波動性、持續性、時間結構五維度

### 💎 RIM 剩餘收益模型估值

嚴格多期剩餘收益模型，估算企業內在價值：

- 8步法逐年滾存 BPS、計算剩餘收益 RE、折現求和
- CAPM 自動計算資本成本（無風險利率 + Beta × 市場風險溢價）
- 悲觀/基準/樂觀三情境輸出具體內在價值與投資建議
- 支援手動調整參數即時重算


### 🤖 ML 智慧預測

本地 ONNX 三引擎推理，無需聯網：

- **情緒引擎**（Engine A）：財報文本 + 量價融合的情緒分析
- **財務引擎**（Engine B）：BiLSTM 財務序列趨勢預測
- **風險引擎**（Engine D）：LightGBM 事前風險預警
- 預測結果帶高/中/低置信度標識

### 🧠 AI 投研助手

一鍵生成結構化投研報告，覆蓋 **基本面、行業景氣、市場情緒、風險事件** 四個維度：

- **聯網搜尋**：基於 Tavily 同時發起多維度查詢，自動過濾低品質域名
- **大模型提煉**：支援 Kimi / DeepSeek 等 OpenAI-compatible 介面，生成帶結論與信源的結構化報告
- **可配置參數**：模型、Base URL、Temperature、搜尋深度、結果數量、時效範圍、輸出語言等均可自訂
- **本地快取**：按股票代碼快取搜尋結果與報告，預設 6 小時，避免重複呼叫
- **信源追溯**：每條結論均可展開檢視原始網頁來源與引用連結

![AI 投研助手](docs/screenshots/ai-research.png)

配置檔案位置：`~/.config/stock-analyzer/ai_config.json`

#### AI 投研設定指南

首次使用需要在「**設定 → AI 投研**」中配置**大模型（LLM）**；**聯網搜尋（Tavily）為選填**，不填 Tavily Key 時 AI 投研以離線模式運行：跳過聯網搜尋，基於本地已下載的財報與行情資料生成報告（報告開頭會顯著標註「未聯網搜尋」）。配置即時生效，點擊「測試連線」驗證通過後即可在個股頁面點擊「AI 投研」生成報告。

**1. 配置 Tavily 聯網搜尋（選填）**

Tavily 是專為 AI 應用設計的搜尋引擎，用於抓取股票相關的公開新聞、公告、研報與社交情緒。不配置時仍可生成離線版報告。

- 造訪 [tavily.com](https://tavily.com) 註冊帳號（免費額度通常足夠個人使用）
- 進入 Dashboard 的 **API Keys** 頁面，點擊 **Create API Key** 生成 Key（格式通常為 `tvly-...`）
- 將 Key 填入「**Tavily API Key**」輸入框；最多可填寫 5 個 Key（用逗號、換行或空格分隔），系統會自動輪詢以因應額度耗盡
- 搜尋深度預設 `basic`（`advanced` 品質更高但費用約為 basic 的 10 倍，免費額度下容易超額），單次查詢結果數預設 20 條，時效範圍預設 180 天

**2. 配置大模型（LLM）**

應用支援 DeepSeek、Kimi（Moonshot 開放平台）和 Kimi Code 三類 OpenAI-compatible 介面。

- **DeepSeek（推薦）**
  - 造訪 [platform.deepseek.com](https://platform.deepseek.com) 註冊並儲值
  - 在 **API Keys** 頁面建立 Key
  - Base URL 保持預設 `https://api.deepseek.com/v1`
  - 模型推薦 `deepseek-v4-pro`（品質更高）或 `deepseek-v4-flash`（更快更便宜）
- **Kimi（Moonshot）**
  - 造訪 [platform.moonshot.cn](https://platform.moonshot.cn) 註冊並建立 API Key
  - Base URL 保持預設 `https://api.moonshot.cn/v1`
  - 模型推薦 `kimi-k2.6` 或 `kimi-k2.5`
- **Kimi Code**
  - 造訪 [kimi.com/code](https://kimi.com/code) 申請 API Key
  - Base URL 保持預設 `https://api.kimi.com/coding/v1`
  - 模型推薦 `kimi-k2.6`

填寫 API Key 後，點擊「**模型名稱**」右側的「**更新模型**」按鈕，應用會呼叫服務商 `/models` 介面拉取當前帳號可用的最新模型列表；如果拉取失敗，下拉框會回退到內建推薦模型。配置完成後點擊「**測試連線**」，成功即可開始使用。

> 💡 **省錢建議**：投研報告 JSON 較長，建議 `max_tokens` 不低於 4096（預設 8192）；Tavily 免費額度有限，可準備多個 Key 備用。

---

## 🚀 5分鐘快速體驗

### 下載即用

從 [Releases](https://github.com/liusaipu/stockfinlens/releases/latest) 下載對應平台安裝包：

| 平台      | 檔案                                    | 系統需求          |
| ------- | ------------------------------------- | ------------- |
| macOS   | `stockfinlens-macos-universal-v*.dmg` | macOS 11+     |
| Windows | `stockfinlens-windows-amd64-v*.zip`   | Windows 10/11 |

### 執行前準備

資料下載等 Python 功能需要 Python 3.10+；本地 ML 預測還需要安裝以下依賴。AI 投研助手需在應用的「設定 → AI 投研」中配置 Tavily 和大模型，詳見下方設定指南。

```bash
# 安裝本地 ML 預測依賴
pip install onnxruntime scikit-learn numpy

# （可選）安裝 akshare 取得完整功能
pip install akshare
```

> **⚠️ Windows 使用者注意**
>
> 請使用 [python.org](https://www.python.org/downloads/) 官方安裝包，**不推薦**使用 Microsoft Store 版本的 Python。
>
> Windows Store 版 Python 是一個 redirector/shim，在透過本應用自動安裝依賴時可能出現 `exit status 9009` 錯誤（找不到 pip 模組），導致 ML 預測等 Python 相關功能無法使用。如已安裝 Windows Store 版，建議解除安裝後從 python.org 重新安裝（安裝時勾選 "Add Python to PATH"）。
>

### 啟動與使用

1. 加入自選股（支援拼音首字母搜尋，如輸入"mt"匹配"茅台"）
2. 下載財報資料（自動從多資料源交叉驗證取得）
3. 點擊「財報透鏡」，生成深度透視報告
4. 檢視右欄報告，使用搜尋框快速定位關注指標

---

## 📸 介面預覽

![財報透鏡報告瀏覽演示](docs/screenshots/demo.gif)

*財報透鏡報告瀏覽演示：A-Score 風險畫像、多維評分與綜合評級等章節一覽。*

📄 想看看報告長什麼樣？[檢視真實生成的範例報告（韋爾股份 603501.SH）](docs/samples/sample-report-603501.md) —— 包含 A-Score 風險畫像、計算溯源、同業比較與 RIM 估值完整輸出。

| 深色模式 - 主介面                              | 淺色模式 - 報告閱讀                                 |
|:---------------------------------------:|:-------------------------------------------:|
| ![dark](docs/screenshots/dark-main.png) | ![light](docs/screenshots/light-report.png) |

| K線圖表                                 | A-Score 風險畫像                           |
|:------------------------------------:|:--------------------------------------:|
| ![kline](docs/screenshots/kline.png) | ![ascore](docs/screenshots/ascore.png) |

---

## 🛠️ 從原始碼建構

### 依賴需求

- Go >= 1.25.0
- Node.js >= 18  
- Python 3.10+
- Wails CLI >= v2.12

```bash
# 安裝 Wails
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# 複製專案
git clone https://github.com/liusaipu/stockfinlens.git
cd stockfinlens

# 安裝前端依賴
cd frontend && npm install && cd ..

# 開發模式（熱重載）
wails dev

# 建構生產版本
wails build
```

詳細建構指南見 [BUILD.md](./docs/BUILD.md)

---

## 📊 技術架構

| 層級 | 技術棧 | 核心能力 |
|------|--------|----------|
| **前端層** | React + TypeScript + Vite | K線透鏡 · 財報展示 · 報告渲染 · 互動設定面板 |
| **Wails 綁定層** | Go + Wails v2 | 本地儲存 · 資料校驗 · 分析編排 · 報告生成 |
| **透視引擎** | Go | 財報透視分析 · A-Score 評分 · RIM 估值 · 可比公司聚焦 |
| **ML 推理層** | Python + ONNX Runtime | 情緒引擎 · 財務引擎 · 風險引擎（純本地推理，無需聯網） |
| **資料源** | 多源聚合 | 公開資料源交叉驗證 · CSV/Excel 匯入 · 可選付費資料源增強 |

---

## 📝 資料說明

**本地儲存路徑**：`~/.config/stock-analyzer/`

- `watchlist.json`：自選股票列表（最多100支）
- `watchlist_groups.json`：自選股分組（一支股票唯一歸屬一個分組）
- `comparables.json`：可比公司配置
- `ai_config.json`：AI 投研配置（LLM + Tavily）
- `data/{symbol}/`：當前生效的財報 JSON
- `data/{symbol}/history/`：歷史歸檔（保留最近3批，支援回溯）
- `reports/{symbol}/`：生成的 Markdown 分析報告

### 多資料源交叉驗證

財報資料透過**多資料源聚合與交叉驗證**取得，自動比對不同管道的財務報表，當單一資料源欄位缺失或存在偏差時，系統會嘗試從備用源補充或校正，確保原始資料的完整性與可靠性。

### StockFinLens 資料源（可選增強）

部分深度資料由開發者透過**付費資料介面**取得並維護。如果使用者遇到極少數股票資料取得不到或欄位缺失的情況，可以在應用內「**設定 → 資料 → StockFinLens 資料源**」中開啟授權，或聯繫開發者協助增加該股票的資料源支援（授權碼可在 [GitHub Issues](https://github.com/liusaipu/stockfinlens/issues) 提交申請取得）。

---

## 🗺️ 路線圖

### 已實現

- [x] 財報透視引擎（含季度/TTM 滾動資料）
- [x] A-Score 風險熱力圖（6維風險評分）
- [x] 行業比較雷達（7項指標 vs 行業均值）
- [x] 可比公司聚焦分析（含智慧推薦）
- [x] 計算溯源放大鏡 (CalcTrace)
- [x] 與上次分析比較 (Diff)
- [x] 即時行情與K線圖表（5圖聯動）
- [x] 個股資金流向分析
- [x] 市場熱點板塊與快速分析
- [x] 技術形態識別與交易活躍度評分
- [x] RIM 剩餘收益模型估值
- [x] ML 三引擎本地推理 (ONNX)
- [x] AI 投研助手（Tavily 聯網搜尋 + Kimi/DeepSeek 大模型）
- [x] Python 依賴自動檢測與一鍵安裝
- [x] 資料源自動切換與品質修復
- [x] 自動更新（GitHub Release 檢測）

### 規劃中

- [ ] 智慧財報問答 (LLM)
- [ ] iOS 行動端 (SwiftUI)

---

## 🤝 參與貢獻

歡迎 Issue 和 PR！請閱讀 [CONTRIBUTING.md](./CONTRIBUTING.md) 瞭解如何參與。

特別感謝：

- [Wails](https://wails.io/) — 跨平台桌面框架
- [Apache ECharts](https://echarts.apache.org/) — K線圖表渲染
- [akshare](https://akshare.xyz/) — A股資料介面

---

## 📄 License

[MIT License](./LICENSE) © 2026 liusaipu

---

<div align="center">

如果 **股票財報透鏡** 幫你看清了財報背後的真相，請 ⭐ **Star** 支援一下！

[回報 Bug](https://github.com/liusaipu/stockfinlens/issues) · [功能建議](https://github.com/liusaipu/stockfinlens/issues) · [下載最新版](https://github.com/liusaipu/stockfinlens/releases)

</div>
