<div align="center">

<img src="./docs/logo.png" width="220" alt="StockFinLens Logo">

# 股票财报透镜 StockFinLens

**面向 A 股与港股投资者的开源桌面财报分析工具**

通过财报拆解、风险画像、同行对比与计算溯源，帮助你更快理解企业财务状况。另集成 **AI 投研助手**，可生成带信源的结构化投研报告。

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/badge/Go-%3E%3D%201.25.0-blue)](https://golang.org)
[![Stars](https://img.shields.io/github/stars/liusaipu/stockfinlens?style=social)](https://github.com/liusaipu/stockfinlens/stargazers)

**简体中文** · [繁體中文](./README.zh-TW.md) · [English](./README.en.md) · [日本語](./README.ja.md)

**适用平台：macOS 11+、Windows 10/11**

[⬇️ 下载最新版](https://github.com/liusaipu/stockfinlens/releases/latest) · [报告问题](https://github.com/liusaipu/stockfinlens/issues/new/choose) · [参与贡献](./CONTRIBUTING.md)

![screenshot-dark](docs/screenshots/main-dark-v1.8.1.png)

![AI 投研助手](docs/screenshots/ai-research.png)

</div>

---

## 🔍 这是什么？

一款专为 **A股/港股** 投资者设计的开源财报透视工具。

就像光学透镜能放大肉眼看不见的细微结构，**股票财报透镜** 帮你穿透冗长的财务报表，看清企业真实的经营状况、潜在风险和内在价值。

> ⚠️ **免责声明**：本工具仅供学习研究使用，不构成投资建议。股市有风险，投资需谨慎。

---

## ✨ 核心透视能力

### 🔬 财报透视分析

从审计意见到分红政策，逐层拆解企业财务健康度：

| 透视维度     | 看清什么                 |
| -------- | -------------------- |
| **审计层**  | 审计意见类型、非标事项、会计政策变更   |
| **资产质量** | 应收账款账龄、存货周转、商誉减值风险   |
| **偿债能力** | 流动/速动比率、资产负债率、利息保障倍数 |
| **盈利透视** | 毛利率趋势、净利率稳定性、ROE杜邦分解 |
| **现金流**  | 经营现金流质量、自由现金流、现金含量   |
| **成长性**  | 营收增长可持续性、利润增长质量      |

### ⚠️ A-Score 风险热力图（A股特供）

专为A股设计的6维风险评分，0-100分量化企业"健康度"：

```
A-Score = 财务造假层(60%) + 破产风险层(20%) + 非财务信号层(20%)
        = M-Score + 现金流偏离 + 应收异常 + 毛利率波动
        + Altman Z-Score + 股权质押/监管问询/减持信号
```

- 🔴 **>70分**：高风险，建议远离
- 🟡 **40-70分**：中等风险，需持续监控
- 🟢 **<40分**：低风险，相对健康

### 📡 行业对比雷达

7项关键财务指标与行业均值实时对标，用 🔴🟡🟢 色块直观展示异常信号：

- ROE、毛利率、营收增长率 vs 行业均值
- 应收账款占比、存货周转率、现金含量、资产负债率异常检测
- 当本地样本不足时，自动接入全市场 fallback 数据补充行业基准

### 🎯 可比公司聚焦分析

添加3-5家同行业公司，自动生成：

- 行业均值/最高/最低对比
- 排名百分位可视化
- 多年度趋势追踪
- 7维度加权评分排序（ROE 25%、毛利率 20%、A-Score 10%等）

### 🔍 计算溯源放大镜

点击任意指标，逐层展开：

- 原始数据来源（哪张表、哪个科目）
- 计算公式（支持标准财务公式）
- 中间计算步骤（拒绝黑箱）

### 📊 与上次分析对比（Diff）

同一只股票再次分析时，自动生成差异对比：

- 评分变化趋势（财务健康度、A-Score 升降）
- 风险新增/解除/持续状态追踪
- 关键指标变动幅度高亮展示

### 📈 TTM 滚动数据分析

突破年度报表时效限制，滚动追踪最近12个月经营表现：

- **季度滚动预警**：检测营收/净利润/毛利率的环比与同比变化
- **TTM 口径**：经营规模、盈利能力、现金流质量三维度滚动评估
- 自动累加最近4个季度，不足时标注"TTM 口径不完整"

### 💰 个股资金流向

追踪主力资金动向，识别市场博弈信号：

- 近1~20日资金流向明细（超大单/大单/中单/小单）
- 主力行为判断：持续流入、观望、流出、散户接盘
- 多源合并：StockFinLens 历史数据 + 东方财富实时当日数据

### 🔥 市场热点板块

实时追踪A股概念板块热度，捕捉市场风口：

- Top 20 热门概念实时排行（成交额、主力净流入、综合得分）
- 成分股一键快速分析（基本面/流动性/舆情/风口关联四宫格）
- 热点与自选股完全隔离，互不影响

### 📁 自选股分组

支持平铺/分组两种视图，一只股票唯一归属一个分组：

- 右键股票「移入分组」可移动到目标分组，同时自动从原分组移出
- 分组内支持拖拽排序，跨组拖拽直接完成移动
- 概念/主题一键建组，自动把相关股票归入新组并清理旧归属

### 📉 技术形态与交易活跃度

技术面与资金面双重验证：

- **联动图表**：K线 + 换手率 + MACD + RSI + 布林带五图联动
- **周期与均线自定义**：分时 / 日线 / 周线 / 月线一键切换，1~6 条均线全自由配置（周期 1~250 日），偏好跨会话保留
- **分时走势**：当日/最近交易日分时图（均价线 + 涨跌色成交量柱），盘中自动刷新；东财/腾讯双数据源容灾
- **技术形态识别**：W底/M顶、均线排列、布林带突破
- **交易活跃度评分**：0-100分量化，基于换手率、成交额、波动性、持续性、时间结构五维度

### 💎 RIM 剩余收益模型估值

严格多期剩余收益模型，估算企业内在价值：

- 8步法逐年滚存 BPS、计算剩余收益 RE、折现求和
- CAPM 自动计算资本成本（无风险利率 + Beta × 市场风险溢价）
- 悲观/基准/乐观三情景输出具体内在价值与投资建议
- 支持手动调整参数实时重算


### 🤖 ML 智能预测

本地 ONNX 三引擎推理，无需联网：

- **情绪引擎**（Engine A）：财报文本 + 量价融合的情绪分析
- **财务引擎**（Engine B）：BiLSTM 财务序列趋势预测
- **风险引擎**（Engine D）：LightGBM 事前风险预警
- 预测结果带高/中/低置信度标识

### 🧠 AI 投研助手

一键生成结构化投研报告，覆盖 **基本面、行业景气、市场情绪、风险事件** 四个维度：

- **联网搜索**：基于 Tavily 同时发起多维度查询，自动过滤低质量域名
- **大模型提炼**：支持 Kimi / DeepSeek 等 OpenAI-compatible 接口，生成带结论与信源的结构化报告
- **可配置参数**：模型、Base URL、Temperature、搜索深度、结果数量、时效范围、输出语言等均可自定义
- **本地缓存**：按股票代码缓存搜索结果与报告，默认 6 小时，避免重复调用
- **信源追溯**：每条结论均可展开查看原始网页来源与引用链接

![AI 投研助手](docs/screenshots/ai-research.png)

配置文件位置：`~/.config/stock-analyzer/ai_config.json`

#### AI 投研设置指南

首次使用需要在「**设置 → AI 投研**」中配置**大模型（LLM）**；**联网搜索（Tavily）为选填**，不填 Tavily Key 时 AI 投研以离线模式运行：跳过联网搜索，基于本地已下载的财报与行情数据生成报告（报告开头会显著标注「未联网搜索」）。配置即时生效，点击「测试连接」验证通过后即可在个股页面点击「AI 投研」生成报告。

**1. 配置 Tavily 联网搜索（选填）**

Tavily 是专为 AI 应用设计的搜索引擎，用于抓取股票相关的公开新闻、公告、研报与社交情绪。不配置时仍可生成离线版报告。

- 访问 [tavily.com](https://tavily.com) 注册账号（免费额度通常足够个人使用）
- 进入 Dashboard 的 **API Keys** 页面，点击 **Create API Key** 生成 Key（格式通常为 `tvly-...`）
- 将 Key 填入「**Tavily API Key**」输入框；最多可填写 5 个 Key（用逗号、换行或空格分隔），系统会自动轮询以应对额度耗尽
- 搜索深度默认 `basic`（`advanced` 质量更高但费用约为 basic 的 10 倍，免费额度下容易超额），单次查询结果数默认 20 条，时效范围默认 180 天

**2. 配置大模型（LLM）**

应用支持 DeepSeek、Kimi（Moonshot 开放平台）和 Kimi Code 三类 OpenAI-compatible 接口。

- **DeepSeek（推荐）**
  - 访问 [platform.deepseek.com](https://platform.deepseek.com) 注册并充值
  - 在 **API Keys** 页面创建 Key
  - Base URL 保持默认 `https://api.deepseek.com/v1`
  - 模型推荐 `deepseek-v4-pro`（质量更高）或 `deepseek-v4-flash`（更快更便宜）
- **Kimi（Moonshot）**
  - 访问 [platform.moonshot.cn](https://platform.moonshot.cn) 注册并创建 API Key
  - Base URL 保持默认 `https://api.moonshot.cn/v1`
  - 模型推荐 `kimi-k2.6` 或 `kimi-k2.5`
- **Kimi Code**
  - 访问 [kimi.com/code](https://kimi.com/code) 申请 API Key
  - Base URL 保持默认 `https://api.kimi.com/coding/v1`
  - 模型推荐 `kimi-k2.6`

填写 API Key 后，点击「**模型名称**」右侧的「**更新模型**」按钮，应用会调用服务商 `/models` 接口拉取当前账号可用的最新模型列表；如果拉取失败，下拉框会回退到内置推荐模型。配置完成后点击「**测试连接**」，成功即可开始使用。

> 💡 **省钱建议**：投研报告 JSON 较长，建议 `max_tokens` 不低于 4096（默认 8192）；Tavily 免费额度有限，可准备多个 Key 备用。

---

## 🚀 5分钟快速体验

### 下载即用

从 [Releases](https://github.com/liusaipu/stockfinlens/releases/latest) 下载对应平台安装包：

| 平台      | 文件                                    | 系统要求          |
| ------- | ------------------------------------- | ------------- |
| macOS   | `stockfinlens-macos-universal-v*.dmg` | macOS 11+     |
| Windows | `stockfinlens-windows-amd64-v*.zip`   | Windows 10/11 |

### 运行前准备

数据下载等 Python 功能需要 Python 3.10+；本地 ML 预测还需要安装以下依赖。AI 投研助手需在应用的「设置 → AI 投研」中配置 Tavily 和大模型，详见下方设置指南。

```bash
# 安装本地 ML 预测依赖
pip install onnxruntime scikit-learn numpy

# （可选）安装 akshare 获取完整功能
pip install akshare
```

> **⚠️ Windows 用户注意**
>
> 请使用 [python.org](https://www.python.org/downloads/) 官方安装包，**不推荐**使用 Microsoft Store 版本的 Python。
>
> Windows Store 版 Python 是一个 redirector/shim，在通过本应用自动安装依赖时可能出现 `exit status 9009` 错误（找不到 pip 模块），导致 ML 预测等 Python 相关功能无法使用。如已安装 Windows Store 版，建议卸载后从 python.org 重新安装（安装时勾选 "Add Python to PATH"）。
>

### 启动与使用

1. 添加自选股（支持拼音首字母搜索，如输入"mt"匹配"茅台"）
2. 下载财报数据（自动从多数据源交叉验证获取）
3. 点击「财报透镜」，生成深度透视报告
4. 查看右栏报告，使用搜索框快速定位关注指标

---

## 📸 界面预览

![财报透镜报告浏览演示](docs/screenshots/demo.gif)

*财报透镜报告浏览演示：A-Score 风险画像、多维评分与综合评级等章节一览。*

📄 想看看报告长什么样？[查看真实生成的样例报告（韦尔股份 603501.SH）](docs/samples/sample-report-603501.md) —— 包含 A-Score 风险画像、计算溯源、同行对比与 RIM 估值完整输出。

| 深色模式 - 主界面                              | 浅色模式 - 报告阅读                                 |
|:---------------------------------------:|:-------------------------------------------:|
| ![dark](docs/screenshots/dark-main.png) | ![light](docs/screenshots/light-report.png) |

| K线图表                                 | A-Score 风险画像                           |
|:------------------------------------:|:--------------------------------------:|
| ![kline](docs/screenshots/kline.png) | ![ascore](docs/screenshots/ascore.png) |

---

## 🛠️ 从源码构建

### 依赖要求

- Go >= 1.25.0
- Node.js >= 18  
- Python 3.10+
- Wails CLI >= v2.12

```bash
# 安装 Wails
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# 克隆项目
git clone https://github.com/liusaipu/stockfinlens.git
cd stockfinlens

# 安装前端依赖
cd frontend && npm install && cd ..

# 开发模式（热重载）
wails dev

# 构建生产版本
wails build
```

详细构建指南见 [BUILD.md](./docs/BUILD.md)

---

## 📊 技术架构

| 层级 | 技术栈 | 核心能力 |
|------|--------|----------|
| **前端层** | React + TypeScript + Vite | K线透镜 · 财报展示 · 报告渲染 · 交互设置面板 |
| **Wails 绑定层** | Go + Wails v2 | 本地存储 · 数据校验 · 分析编排 · 报告生成 |
| **透视引擎** | Go | 财报透视分析 · A-Score 评分 · RIM 估值 · 可比公司聚焦 |
| **ML 推理层** | Python + ONNX Runtime | 情绪引擎 · 财务引擎 · 风险引擎（纯本地推理，无需联网） |
| **数据源** | 多源聚合 | 公开数据源交叉验证 · CSV/Excel 导入 · 可选付费数据源增强 |

---

## 📝 数据说明

**本地存储路径**：`~/.config/stock-analyzer/`

- `watchlist.json`：自选股票列表（最多100只）
- `watchlist_groups.json`：自选股分组（一只股票唯一归属一个分组）
- `comparables.json`：可比公司配置
- `ai_config.json`：AI 投研配置（LLM + Tavily）
- `data/{symbol}/`：当前生效的财报 JSON
- `data/{symbol}/history/`：历史归档（保留最近3批，支持回溯）
- `reports/{symbol}/`：生成的 Markdown 分析报告

### 多数据源交叉验证

财报数据通过**多数据源聚合与交叉验证**获取，自动比对不同渠道的财务报表，当单一数据源字段缺失或存在偏差时，系统会尝试从备用源补充或校正，确保原始数据的完整性与可靠性。

### StockFinLens 数据源（可选增强）

部分深度数据由开发者通过**付费数据接口**获取并维护。如果用户遇到极少数股票数据获取不到或字段缺失的情况，可以在应用内「**设置 → 数据 → StockFinLens 数据源**」中开启授权，或联系开发者协助增加该股票的数据源支持（授权码可在 [GitHub Issues](https://github.com/liusaipu/stockfinlens/issues) 提交申请获取）。

---

## 🗺️ 路线图

### 已实现

- [x] 财报透视引擎（含季度/TTM 滚动数据）
- [x] A-Score 风险热力图（6维风险评分）
- [x] 行业对比雷达（7项指标 vs 行业均值）
- [x] 可比公司聚焦分析（含智能推荐）
- [x] 计算溯源放大镜 (CalcTrace)
- [x] 与上次分析对比 (Diff)
- [x] 实时行情与K线图表（5图联动）
- [x] 个股资金流向分析
- [x] 市场热点板块与快速分析
- [x] 技术形态识别与交易活跃度评分
- [x] RIM 剩余收益模型估值
- [x] ML 三引擎本地推理 (ONNX)
- [x] AI 投研助手（Tavily 联网搜索 + Kimi/DeepSeek 大模型）
- [x] Python 依赖自动检测与一键安装
- [x] 数据源自动切换与质量修复
- [x] 自动更新（GitHub Release 检测）

### 规划中

- [ ] 智能财报问答 (LLM)
- [ ] iOS 移动端 (SwiftUI)

---

## 🤝 参与贡献

欢迎 Issue 和 PR！请阅读 [CONTRIBUTING.md](./CONTRIBUTING.md) 了解如何参与。

特别感谢：

- [Wails](https://wails.io/) — 跨平台桌面框架
- [Apache ECharts](https://echarts.apache.org/) — K线图表渲染
- [akshare](https://akshare.xyz/) — A股数据接口

---

## 📄 License

[MIT License](./LICENSE) © 2026 liusaipu

---

<div align="center">

如果 **股票财报透镜** 帮你看清了财报背后的真相，请 ⭐ **Star** 支持一下！

[报告 Bug](https://github.com/liusaipu/stockfinlens/issues) · [功能建议](https://github.com/liusaipu/stockfinlens/issues) · [下载最新版](https://github.com/liusaipu/stockfinlens/releases)

</div>
