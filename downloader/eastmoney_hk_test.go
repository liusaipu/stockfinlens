package downloader

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// hkMockServer 按 reportName 分发 mock 响应的东财港股 F10 接口
func hkMockServer(t *testing.T, responses map[string]string, assertFilter func(string)) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reportName := r.URL.Query().Get("reportName")
		if assertFilter != nil {
			assertFilter(r.URL.Query().Get("filter"))
		}
		body, ok := responses[reportName]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprintf(w, `{"success":false,"message":"unknown reportName %s"}`, reportName)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// withHKMockBase 替换港股 F10 接口地址为 mock server，测试结束后恢复
func withHKMockBase(t *testing.T, srv *httptest.Server) {
	t.Helper()
	old := hkF10APIBase
	hkF10APIBase = srv.URL
	t.Cleanup(func() { hkF10APIBase = old })
}

// TestDownloadHKFinancialsFromEastMoney 验证 Go 原生港股链路与 Python 链路口径一致：
// 科目映射、合并科目、按年聚合（同年后报告期覆盖先报告期）、主要指标补充与百分比转小数、
// 年份降序与 maxYears 裁剪。
func TestDownloadHKFinancialsFromEastMoney(t *testing.T) {
	responses := map[string]string{
		hkSummaryReportName: `{
			"success": true, "message": "ok", "code": 0,
			"result": {"pages": 1, "data": [{"REPORT_LIST": [
				{"SECUCODE":"00700.HK","REPORT_DATE":"2024-12-31 00:00:00","REPORT_TYPE":"年报"},
				{"SECUCODE":"00700.HK","REPORT_DATE":"2024-06-30 00:00:00","REPORT_TYPE":"中报"},
				{"SECUCODE":"00700.HK","REPORT_DATE":"2024-03-31 00:00:00","REPORT_TYPE":"一季报"},
				{"SECUCODE":"00700.HK","REPORT_DATE":"2023-12-31 00:00:00","REPORT_TYPE":"年报"}
			]}]}
		}`,
		hkBalanceReportName: `{
			"success": true, "message": "ok", "code": 0,
			"result": {"count": 6, "data": [
				{"REPORT_DATE":"2024-12-31 00:00:00","STD_ITEM_CODE":"001","STD_ITEM_NAME":"总资产","AMOUNT":1000},
				{"REPORT_DATE":"2024-12-31 00:00:00","STD_ITEM_CODE":"002","STD_ITEM_NAME":"应付帐款","AMOUNT":100},
				{"REPORT_DATE":"2024-12-31 00:00:00","STD_ITEM_CODE":"003","STD_ITEM_NAME":"应付票据","AMOUNT":50},
				{"REPORT_DATE":"2024-06-30 00:00:00","STD_ITEM_CODE":"001","STD_ITEM_NAME":"总资产","AMOUNT":900},
				{"REPORT_DATE":"2024-03-31 00:00:00","STD_ITEM_CODE":"001","STD_ITEM_NAME":"总资产","AMOUNT":800},
				{"REPORT_DATE":"2023-12-31 00:00:00","STD_ITEM_CODE":"001","STD_ITEM_NAME":"总资产","AMOUNT":700},
				{"REPORT_DATE":"2023-12-31 00:00:00","STD_ITEM_CODE":"004","STD_ITEM_NAME":"现金及等价物","AMOUNT":null}
			]}
		}`,
		hkIncomeReportName: `{
			"success": true, "message": "ok", "code": 0,
			"result": {"count": 2, "data": [
				{"REPORT_DATE":"2024-12-31 00:00:00","STD_ITEM_CODE":"001","STD_ITEM_NAME":"营业额","AMOUNT":900},
				{"REPORT_DATE":"2023-12-31 00:00:00","STD_ITEM_CODE":"001","STD_ITEM_NAME":"营业额","AMOUNT":600}
			]}
		}`,
		hkCashFlowReportName: `{
			"success": true, "message": "ok", "code": 0,
			"result": {"count": 1, "data": [
				{"REPORT_DATE":"2024-12-31 00:00:00","STD_ITEM_CODE":"001","STD_ITEM_NAME":"经营业务现金净额","AMOUNT":300}
			]}
		}`,
		hkIndicatorReportName: `{
			"success": true, "message": "ok", "code": 0,
			"result": {"count": 2, "data": [
				{"REPORT_DATE":"2024-12-31 00:00:00","STD_REPORT_DATE":"2024-12-31 00:00:00","ROE_AVG":18.0,"ROE_YEARLY":20.0,"GROSS_PROFIT_RATIO":56.0,"OPERATE_INCOME":950,"DEBT_ASSET_RATIO":40.0},
				{"REPORT_DATE":"2024-06-30 00:00:00","STD_REPORT_DATE":"2024-06-30 00:00:00","ROE_AVG":11.0,"ROE_YEARLY":15.0,"GROSS_PROFIT_RATIO":50.0,"OPERATE_INCOME":700}
			]}
		}`,
	}

	var sawFilter bool
	srv := hkMockServer(t, responses, func(filter string) {
		if strings.Contains(filter, `(SECUCODE="00700.HK")`) {
			sawFilter = true
		}
	})
	withHKMockBase(t, srv)

	data, err := downloadHKFinancialsFromEastMoney(context.Background(), "00700", 1)
	if err != nil {
		t.Fatalf("downloadHKFinancialsFromEastMoney failed: %v", err)
	}
	if !sawFilter {
		t.Error("请求 filter 未包含 SECUCODE=\"00700.HK\"")
	}

	if data.Symbol != "HK00700" {
		t.Errorf("Symbol = %q, want HK00700", data.Symbol)
	}

	// maxYears=1：只保留 2024，2023 数据被裁剪
	if len(data.Years) != 1 || data.Years[0] != "2024" {
		t.Fatalf("Years = %v, want [2024]", data.Years)
	}

	// 科目映射：总资产 -> 资产合计（原名称也保留）
	// 同年多报告期按行降序处理后写覆盖先写：2024-03-31 的 800 最终生效
	if got := data.BalanceSheet["资产合计"]["2024"]; got != 800 {
		t.Errorf("资产合计[2024] = %v, want 800（一季报覆盖年报）", got)
	}
	if got := data.BalanceSheet["总资产"]["2024"]; got != 800 {
		t.Errorf("总资产[2024] = %v, want 800（保留原始科目名）", got)
	}
	if _, ok := data.BalanceSheet["资产合计"]["2023"]; ok {
		t.Error("资产合计[2023] 应被 maxYears 裁剪")
	}

	// AMOUNT 为 null 的行被跳过
	if _, ok := data.BalanceSheet["货币资金"]; ok {
		t.Error("AMOUNT=null 的现金及等价物不应产生货币资金科目")
	}

	// 合并科目：应付票据及应付账款 = 应付账款 + 应付票据
	if got := data.BalanceSheet["应付票据及应付账款"]["2024"]; got != 150 {
		t.Errorf("应付票据及应付账款[2024] = %v, want 150", got)
	}

	// 利润表映射 + 主要指标覆盖：营业额 -> 营业收入 900，随后被指标 OPERATE_INCOME 覆盖
	// （指标行降序，2024-06-30 后处理，最终 700）
	if got := data.IncomeStatement["营业收入"]["2024"]; got != 700 {
		t.Errorf("营业收入[2024] = %v, want 700（指标覆盖报表值）", got)
	}
	// ROE_YEARLY 与 ROE_AVG 都映射到净资产收益率，ROE_YEARLY 后写生效；同年中报行最后生效
	if got := data.IncomeStatement["净资产收益率"]["2024"]; got != 15.0 {
		t.Errorf("净资产收益率[2024] = %v, want 15（ROE_YEARLY + 后行覆盖）", got)
	}
	// 百分比字段转小数
	if got := data.IncomeStatement["毛利率"]["2024"]; got != 0.5 {
		t.Errorf("毛利率[2024] = %v, want 0.5（50%% 转小数）", got)
	}
	// 资产负债率只在年报行出现，中转行无该字段不覆盖
	if got := data.IncomeStatement["资产负债率"]["2024"]; got != 0.4 {
		t.Errorf("资产负债率[2024] = %v, want 0.4", got)
	}

	// 现金流量表映射
	if got := data.CashFlow["经营活动现金流量净额"]["2024"]; got != 300 {
		t.Errorf("经营活动现金流量净额[2024] = %v, want 300", got)
	}
}

// TestDownloadHKFinancialsFromEastMoneyYearsSort 验证多年份降序与全部保留
func TestDownloadHKFinancialsFromEastMoneyYearsSort(t *testing.T) {
	responses := map[string]string{
		hkSummaryReportName: `{"success":true,"result":{"pages":1,"data":[{"REPORT_LIST":[
			{"REPORT_DATE":"2024-12-31 00:00:00","REPORT_TYPE":"年报"},
			{"REPORT_DATE":"2023-12-31 00:00:00","REPORT_TYPE":"年报"},
			{"REPORT_DATE":"2022-12-31 00:00:00","REPORT_TYPE":"年报"}
		]}]}}`,
		hkBalanceReportName: `{"success":true,"result":{"count":3,"data":[
			{"REPORT_DATE":"2024-12-31 00:00:00","STD_ITEM_NAME":"总资产","AMOUNT":100},
			{"REPORT_DATE":"2023-12-31 00:00:00","STD_ITEM_NAME":"总资产","AMOUNT":90},
			{"REPORT_DATE":"2022-12-31 00:00:00","STD_ITEM_NAME":"总资产","AMOUNT":80}
		]}}`,
		hkIncomeReportName:    `{"success":true,"result":{"count":0,"data":[]}}`,
		hkCashFlowReportName:  `{"success":true,"result":{"count":0,"data":[]}}`,
		hkIndicatorReportName: `{"success":true,"result":{"count":0,"data":[]}}`,
	}
	srv := hkMockServer(t, responses, nil)
	withHKMockBase(t, srv)

	data, err := downloadHKFinancialsFromEastMoney(context.Background(), "00700", 5)
	if err != nil {
		t.Fatalf("downloadHKFinancialsFromEastMoney failed: %v", err)
	}
	want := []string{"2024", "2023", "2022"}
	if len(data.Years) != len(want) {
		t.Fatalf("Years = %v, want %v", data.Years, want)
	}
	for i := range want {
		if data.Years[i] != want[i] {
			t.Fatalf("Years = %v, want %v", data.Years, want)
		}
	}
	if got := data.BalanceSheet["资产合计"]["2022"]; got != 80 {
		t.Errorf("资产合计[2022] = %v, want 80", got)
	}
}

// TestDownloadHKFinancialsFromEastMoneyNoData 报告期接口失败时应返回错误（触发上层 Python 兜底）
func TestDownloadHKFinancialsFromEastMoneyNoData(t *testing.T) {
	responses := map[string]string{
		hkSummaryReportName: `{"success":false,"message":"stock not found"}`,
	}
	srv := hkMockServer(t, responses, nil)
	withHKMockBase(t, srv)

	_, err := downloadHKFinancialsFromEastMoney(context.Background(), "99999", 5)
	if err == nil {
		t.Fatal("接口返回失败时应返回 error")
	}
	if !strings.Contains(err.Error(), "获取港股报告期列表失败") {
		t.Errorf("错误信息应包含报告期获取失败原因, got: %v", err)
	}
}

// TestDownloadHKFinancialsFromEastMoneySheetFailureTolerated 单张表失败按空表处理，
// 只要其余表有数据就正常返回（与 Python 链路 fetch_report_sheet 容错一致）
func TestDownloadHKFinancialsFromEastMoneySheetFailureTolerated(t *testing.T) {
	responses := map[string]string{
		hkSummaryReportName: `{"success":true,"result":{"pages":1,"data":[{"REPORT_LIST":[
			{"REPORT_DATE":"2024-12-31 00:00:00","REPORT_TYPE":"年报"}
		]}]}}`,
		hkBalanceReportName:   `{"success":false,"message":"internal error"}`,
		hkIncomeReportName:    `{"success":true,"result":{"count":1,"data":[{"REPORT_DATE":"2024-12-31 00:00:00","STD_ITEM_NAME":"营业额","AMOUNT":900}]}}`,
		hkCashFlowReportName:  `{"success":true,"result":{"count":0,"data":[]}}`,
		hkIndicatorReportName: `{"success":true,"result":{"count":0,"data":[]}}`,
	}
	srv := hkMockServer(t, responses, nil)
	withHKMockBase(t, srv)

	data, err := downloadHKFinancialsFromEastMoney(context.Background(), "00700", 5)
	if err != nil {
		t.Fatalf("单表失败不应阻断整体下载: %v", err)
	}
	if got := data.IncomeStatement["营业收入"]["2024"]; got != 900 {
		t.Errorf("营业收入[2024] = %v, want 900", got)
	}
	if len(data.BalanceSheet) != 0 {
		t.Errorf("失败的资产负债表应为空表, got %d items", len(data.BalanceSheet))
	}
}
