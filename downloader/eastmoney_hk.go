package downloader

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// hkF10APIBase 东方财富港股 F10 数据中心接口（akshare stock_financial_hk_report_em 的上游）。
// 声明为变量以便测试替换为 httptest Server。
var hkF10APIBase = "https://datacenter.eastmoney.com/securities/api/data/v1/get"

// 港股三大报表 reportName 与 columns（与 akshare stock_financial_hk_report_em 保持一致）
const (
	hkSummaryReportName   = "RPT_CUSTOM_HKSK_APPFN_CASHFLOW_SUMMARY"
	hkSummaryColumns      = "SECUCODE,SECURITY_CODE,SECURITY_NAME_ABBR,START_DATE,REPORT_DATE,FISCAL_YEAR,CURRENCY,ACCOUNT_STANDARD,REPORT_TYPE"
	hkBalanceReportName   = "RPT_HKF10_FN_BALANCE_PC"
	hkBalanceColumns      = "SECUCODE,SECURITY_CODE,SECURITY_NAME_ABBR,ORG_CODE,REPORT_DATE,DATE_TYPE_CODE,FISCAL_YEAR,STD_ITEM_CODE,STD_ITEM_NAME,AMOUNT,STD_REPORT_DATE"
	hkIncomeReportName    = "RPT_HKF10_FN_INCOME_PC"
	hkIncomeColumns       = "SECUCODE,SECURITY_CODE,SECURITY_NAME_ABBR,ORG_CODE,REPORT_DATE,DATE_TYPE_CODE,FISCAL_YEAR,START_DATE,STD_ITEM_CODE,STD_ITEM_NAME,AMOUNT"
	hkCashFlowReportName  = "RPT_HKF10_FN_CASHFLOW_PC"
	hkCashFlowColumns     = hkIncomeColumns
	hkIndicatorReportName = "RPT_HKF10_FN_MAININDICATOR"
)

// hkItemNameMap 港股财报科目名 -> A 股分析器标准名称（支持一对多）。
// 与 scripts/fetch_hk_financials.py 的 ITEM_NAME_MAP 保持一致。
var hkItemNameMap = map[string][]string{
	// 资产负债表
	"总资产":         {"资产合计"},
	"总负债":         {"负债合计"},
	"股东权益":        {"所有者权益合计", "归母所有者权益合计"},
	"总权益":         {"所有者权益合计", "归母所有者权益合计"},
	"净资产":         {"所有者权益合计", "归母所有者权益合计"},
	"流动资产合计":      {"流动资产合计"},
	"流动负债合计":      {"流动负债合计"},
	"现金及等价物":      {"货币资金"},
	"存货":          {"存货"},
	"应收帐款":        {"应收账款"},
	"应收票据":        {"应收票据"},
	"预付款按金及其他应收款": {"预付款项"},
	"预付款项":        {"预付款项"},
	"应付帐款":        {"应付账款"},
	"应付票据":        {"应付票据"},
	"预收款项":        {"预收款项"},
	"其他应付款及应计费用":  {"其他应付款"},
	"物业厂房及设备":     {"固定资产"},
	"在建工程":        {"在建工程"},
	"工程物资":        {"工程物资"},
	"无形资产":        {"无形资产"},
	"商誉":          {"商誉"},
	"长期投资":        {"长期股权投资"},
	"其他投资":        {"其他权益工具投资"},
	"指定以公允价值记账之金融资产":     {"可供出售金融资产"},
	"指定以公允价值记账之金融资产(流动)": {"交易性金融资产"},
	"短期投资":        {"交易性金融资产"},
	"递延税项资产":      {"递延所得税资产"},
	"短期贷款":        {"短期借款"},
	"长期贷款":        {"长期借款"},
	"一年内到期的非流动负债": {"一年内到期的非流动负债"},
	"应付债券":        {"应付债券"},
	"租赁负债":        {"租赁负债"},
	"长期应付款":       {"长期应付款"},
	"递延税项负债":      {"递延所得税负债"},
	"其他非流动负债":     {"其他非流动负债"},
	"少数股东权益":      {"少数股东权益"},
	"股本":          {"股本"},
	"储备":          {"未分配利润"},
	// 利润表
	"营业额":     {"营业收入"},
	"营运收入":    {"营业收入"},
	"销售成本":    {"营业成本"},
	"毛利":      {"毛利润"},
	"其他收入":    {"其他收益"},
	"其他收益":    {"营业外收入"},
	"销售及分销费用": {"销售费用"},
	"行政开支":    {"管理费用"},
	"研发费用":    {"研发费用"},
	"融资成本":    {"财务费用"},
	"经营溢利":    {"营业利润"},
	"除税前溢利":   {"利润总额"},
	"税项":      {"所得税费用"},
	"除税后溢利":   {"净利润"},
	"股东应占溢利":  {"归母净利润", "净利润"},
	"少数股东损益":  {"少数股东损益"},
	"每股基本盈利":  {"基本每股收益"},
	"每股摊薄盈利":  {"稀释每股收益"},
	// 现金流量表
	"经营业务现金净额": {"经营活动现金流量净额"},
	"投资业务现金净额": {"投资活动现金流量净额"},
	"融资业务现金净额": {"筹资活动现金流量净额"},
	"现金净额":     {"现金及现金等价物净增加额"},
	"期末现金":     {"期末现金及现金等价物余额"},
}

// hkIndicatorField 主要指标字段映射，顺序有意义：ROE_AVG 在前、ROE_YEARLY 在后，
// 两者都映射到「净资产收益率」，同行内后者覆盖前者（与 Python 链路 dict 顺序一致）。
var hkIndicatorFields = []struct {
	src     string
	dst     string
	percent bool // 百分比字段转为小数（适配 A 股分析器习惯）
}{
	{"ROE_AVG", "净资产收益率", false},
	{"ROE_YEARLY", "净资产收益率", false},
	{"GROSS_PROFIT_RATIO", "毛利率", true},
	{"OPERATE_INCOME", "营业收入", false},
	{"HOLDER_PROFIT", "净利润", false},
	{"BASIC_EPS", "基本每股收益", false},
	{"DEBT_ASSET_RATIO", "资产负债率", true},
	{"CURRENT_RATIO", "流动比率", false},
	{"OPERATE_INCOME_YOY", "营业收入增长率", true},
	{"HOLDER_PROFIT_YOY", "净利润增长率", true},
}

// hkStatementRow 港股报表行
type hkStatementRow struct {
	ReportDate  string          `json:"REPORT_DATE"`
	StdItemName string          `json:"STD_ITEM_NAME"`
	Amount      json.RawMessage `json:"AMOUNT"`
}

// hkDataCenterResponse 东财 datacenter 接口通用响应信封
type hkDataCenterResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Result  *struct {
		Count int               `json:"count"`
		Data  []json.RawMessage `json:"data"`
	} `json:"result"`
}

// downloadHKFinancialsFromEastMoney 通过东财港股 F10 数据中心接口下载港股财报。
// 字段口径与 scripts/fetch_hk_financials.py（akshare 链路）严格对齐：
// 同样的报告期列表（REPORT_LIST 全量）、同样的科目映射、同样的合并科目、
// 同样的主要指标补充与百分比转小数约定，产出结构为 {科目: {年份: 金额}}。
func downloadHKFinancialsFromEastMoney(ctx context.Context, code string, maxYears int) (*FinancialReportData, error) {
	// 1. 获取全部报告期（与 akshare 一致：不过滤报告类型，取 REPORT_LIST 全量日期）
	dates, err := fetchHKReportDates(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("获取港股报告期列表失败: %w", err)
	}
	if len(dates) == 0 {
		return nil, fmt.Errorf("未找到任何财报数据，该股票可能尚未发布财报")
	}

	// 2. 并发下载三张表（单表失败按空表处理，与 Python 链路 fetch_report_sheet 的容错一致）
	sheets := []struct {
		reportName string
		columns    string
	}{
		{hkBalanceReportName, hkBalanceColumns},
		{hkIncomeReportName, hkIncomeColumns},
		{hkCashFlowReportName, hkCashFlowColumns},
	}
	rows := make([][]hkStatementRow, len(sheets))
	var wg sync.WaitGroup
	for i, s := range sheets {
		wg.Add(1)
		go func(i int, reportName, columns string) {
			defer wg.Done()
			defer func() { _ = recover() }()
			r, err := fetchHKStatement(ctx, code, reportName, columns, dates)
			if err == nil {
				rows[i] = r
			}
		}(i, s.reportName, s.columns)
	}
	wg.Wait()

	result := &FinancialReportData{
		Symbol:          "HK" + code,
		BalanceSheet:    addHKCombinedItems(parseHKSheet(rows[0])),
		IncomeStatement: addHKCombinedItems(parseHKSheet(rows[1])),
		CashFlow:        addHKCombinedItems(parseHKSheet(rows[2])),
	}

	// 3. 主要指标补充 ROE、毛利率等关键字段（失败不阻断，与 Python 链路一致）
	if indicators, err := fetchHKAnalysisIndicators(ctx, code); err == nil {
		for year, vals := range indicators {
			for k, v := range vals {
				if result.IncomeStatement[k] == nil {
					result.IncomeStatement[k] = make(map[string]float64)
				}
				result.IncomeStatement[k][year] = v
			}
		}
	}

	// 4. 收集所有出现过的年份，降序，按 maxYears 裁剪
	yearSet := make(map[string]struct{})
	for _, sheet := range []map[string]map[string]float64{result.BalanceSheet, result.IncomeStatement, result.CashFlow} {
		for _, itemMap := range sheet {
			for y := range itemMap {
				yearSet[y] = struct{}{}
			}
		}
	}
	years := make([]string, 0, len(yearSet))
	for y := range yearSet {
		years = append(years, y)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(years)))
	if maxYears > 0 && len(years) > maxYears {
		years = years[:maxYears]
		keep := make(map[string]struct{}, len(years))
		for _, y := range years {
			keep[y] = struct{}{}
		}
		for _, sheet := range []map[string]map[string]float64{result.BalanceSheet, result.IncomeStatement, result.CashFlow} {
			for _, itemMap := range sheet {
				for y := range itemMap {
					if _, ok := keep[y]; !ok {
						delete(itemMap, y)
					}
				}
			}
		}
	}
	result.Years = years

	if len(result.Years) == 0 {
		return nil, fmt.Errorf("未获取到任何年报数据")
	}
	return result, nil
}

// hkReportDatesURL 构造报告期列表请求 URL（导出给测试断言参数用）
func hkReportDatesURL(code string) string {
	q := url.Values{}
	q.Set("reportName", hkSummaryReportName)
	q.Set("columns", hkSummaryColumns)
	q.Set("quoteColumns", "")
	q.Set("filter", fmt.Sprintf(`(SECUCODE="%s.HK")`, code))
	q.Set("source", "F10")
	q.Set("client", "PC")
	return hkF10APIBase + "?" + q.Encode()
}

// fetchHKReportDates 获取港股全部报告期（yyyy-mm-dd，接口返回降序）。
// 与 Python 链路一致：REPORT_LIST 全量日期，不按 REPORT_TYPE 过滤
// （Python 脚本传 indicator="年报"，akshare 只识别 "年度"，实际不过滤）。
func fetchHKReportDates(ctx context.Context, code string) ([]string, error) {
	resp, err := httpGetWithReferer(ctx, hkReportDatesURL(code), "https://emweb.securities.eastmoney.com/")
	if err != nil {
		return nil, err
	}
	var summary struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
		Result  *struct {
			Data []struct {
				ReportList []struct {
					ReportDate string `json:"REPORT_DATE"`
					ReportType string `json:"REPORT_TYPE"`
				} `json:"REPORT_LIST"`
			} `json:"data"`
		} `json:"result"`
	}
	if err := json.Unmarshal(resp, &summary); err != nil {
		return nil, fmt.Errorf("解析报告期列表失败: %w", err)
	}
	if !summary.Success || summary.Result == nil || len(summary.Result.Data) == 0 {
		return nil, fmt.Errorf("报告期列表接口返回失败: %s", summary.Message)
	}
	var dates []string
	for _, item := range summary.Result.Data[0].ReportList {
		if d := hkDatePart(item.ReportDate); d != "" {
			dates = append(dates, d)
		}
	}
	return dates, nil
}

// fetchHKStatement 下载指定报表全部行（REPORT_DATE 降序、STD_ITEM_CODE 升序）。
// pageSize 置空时接口返回全部数据（与 akshare 一致）。
func fetchHKStatement(ctx context.Context, code, reportName, columns string, dates []string) ([]hkStatementRow, error) {
	quoted := make([]string, len(dates))
	for i, d := range dates {
		quoted[i] = "'" + d + "'"
	}
	q := url.Values{}
	q.Set("reportName", reportName)
	q.Set("columns", columns)
	q.Set("quoteColumns", "")
	q.Set("filter", fmt.Sprintf(`(SECUCODE="%s.HK")(REPORT_DATE in (%s))`, code, strings.Join(quoted, ",")))
	q.Set("pageNumber", "1")
	q.Set("pageSize", "")
	q.Set("sortTypes", "-1,1")
	q.Set("sortColumns", "REPORT_DATE,STD_ITEM_CODE")
	q.Set("source", "F10")
	q.Set("client", "PC")

	resp, err := httpGetWithReferer(ctx, hkF10APIBase+"?"+q.Encode(), "https://emweb.securities.eastmoney.com/")
	if err != nil {
		return nil, err
	}
	var dcResp hkDataCenterResponse
	if err := json.Unmarshal(resp, &dcResp); err != nil {
		return nil, fmt.Errorf("解析报表数据失败: %w", err)
	}
	if !dcResp.Success || dcResp.Result == nil {
		return nil, fmt.Errorf("报表接口返回失败: %s", dcResp.Message)
	}
	rows := make([]hkStatementRow, 0, len(dcResp.Result.Data))
	for _, raw := range dcResp.Result.Data {
		var row hkStatementRow
		if err := json.Unmarshal(raw, &row); err != nil {
			continue
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// fetchHKAnalysisIndicators 获取港股主要指标，返回 {year: {指标名: 值}}。
// 与 Python 链路 fetch_analysis_indicators 一致：pageSize=9、STD_REPORT_DATE 降序、
// 不按 DATE_TYPE_CODE 过滤（脚本传 indicator="年报"，akshare 实际未过滤）。
func fetchHKAnalysisIndicators(ctx context.Context, code string) (map[string]map[string]float64, error) {
	q := url.Values{}
	q.Set("reportName", hkIndicatorReportName)
	q.Set("columns", "HKF10_FN_MAININDICATOR")
	q.Set("quoteColumns", "")
	q.Set("pageNumber", "1")
	q.Set("pageSize", "9")
	q.Set("sortTypes", "-1")
	q.Set("sortColumns", "STD_REPORT_DATE")
	q.Set("source", "F10")
	q.Set("client", "PC")
	q.Set("filter", fmt.Sprintf(`(SECUCODE="%s.HK")`, code))

	resp, err := httpGetWithReferer(ctx, hkF10APIBase+"?"+q.Encode(), "https://emweb.securities.eastmoney.com/")
	if err != nil {
		return nil, err
	}
	var dcResp hkDataCenterResponse
	if err := json.Unmarshal(resp, &dcResp); err != nil {
		return nil, fmt.Errorf("解析主要指标失败: %w", err)
	}
	if !dcResp.Success || dcResp.Result == nil {
		return nil, fmt.Errorf("主要指标接口返回失败: %s", dcResp.Message)
	}

	result := make(map[string]map[string]float64)
	// 行按 STD_REPORT_DATE 降序，同一年份后面的行（更早报告期）覆盖前面的，与 Python 迭代语义一致
	for _, raw := range dcResp.Result.Data {
		var row map[string]any
		if err := json.Unmarshal(raw, &row); err != nil {
			continue
		}
		dateStr, _ := row["REPORT_DATE"].(string)
		year := hkYearPart(dateStr)
		if year == "" {
			continue
		}
		d := result[year]
		if d == nil {
			d = make(map[string]float64)
			result[year] = d
		}
		for _, f := range hkIndicatorFields {
			rawVal, ok := row[f.src]
			if !ok || rawVal == nil {
				continue
			}
			val := parseAnyFloat(rawVal)
			if f.percent {
				val = val / 100.0
			}
			d[f.dst] = val
		}
	}
	return result, nil
}

// parseHKSheet 解析报表行为 {科目名: {年份: 金额}}，同时写入映射后的标准名称。
// 与 Python 链路 parse_sheet 一致：按行顺序处理，同一 (科目, 年份) 后写覆盖先写
// （行按 REPORT_DATE 降序，即同一年份更早报告期的值最终生效）。
func parseHKSheet(rows []hkStatementRow) map[string]map[string]float64 {
	result := make(map[string]map[string]float64)
	for _, row := range rows {
		name := strings.TrimSpace(row.StdItemName)
		year := hkYearPart(row.ReportDate)
		amount, ok := hkParseAmount(row.Amount)
		if name == "" || year == "" || !ok {
			continue
		}
		setHKItem(result, name, year, amount)
		for _, mapped := range hkItemNameMap[name] {
			if mapped != "" && mapped != name {
				setHKItem(result, mapped, year, amount)
			}
		}
	}
	return result
}

func setHKItem(sheet map[string]map[string]float64, name, year string, amount float64) {
	if sheet[name] == nil {
		sheet[name] = make(map[string]float64)
	}
	sheet[name][year] = amount
}

// addHKCombinedItems 补充 A 股常见的合并科目，与 Python 链路 add_combined_items 一致：
// 应付票据及应付账款 = 应付账款 + 应付票据；应收票据及应收账款 = 应收账款 + 应收票据。
func addHKCombinedItems(sheet map[string]map[string]float64) map[string]map[string]float64 {
	mergePair := func(a, b, combined string) {
		if sheet[a] == nil && sheet[b] == nil {
			return
		}
		yearSet := make(map[string]struct{})
		for y := range sheet[a] {
			yearSet[y] = struct{}{}
		}
		for y := range sheet[b] {
			yearSet[y] = struct{}{}
		}
		out := make(map[string]float64)
		for y := range yearSet {
			v := sheet[a][y] + sheet[b][y]
			if v != 0 {
				out[y] = v
			}
		}
		sheet[combined] = out
	}
	mergePair("应付账款", "应付票据", "应付票据及应付账款")
	mergePair("应收账款", "应收票据", "应收票据及应收账款")
	return sheet
}

// hkDatePart 提取 "2025-12-31 00:00:00" 的日期部分 "2025-12-31"
func hkDatePart(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, ' '); i >= 0 {
		s = s[:i]
	}
	return s
}

// hkYearPart 提取报告期年份（"2025-12-31 00:00:00" -> "2025"）
func hkYearPart(s string) string {
	d := hkDatePart(s)
	if len(d) < 4 {
		return ""
	}
	y := d[:4]
	if _, err := strconv.Atoi(y); err != nil {
		return ""
	}
	return y
}

// hkParseAmount 解析 AMOUNT（可能为数字、数字字符串或 null）
func hkParseAmount(raw json.RawMessage) (float64, bool) {
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "null" {
		return 0, false
	}
	s = strings.Trim(s, `"`)
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}
