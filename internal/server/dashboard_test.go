package server_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDashboardLedgerAndExamples(t *testing.T) {
	h := newEngine(t)

	// 先记两笔，汇总页的真实账本场景应该能读到。
	code, out := do(t, h, http.MethodPost, "/api/transactions", map[string]string{
		"type": "收入", "amount_yuan": "1000.00", "category": "工资",
		"note": "工资", "occurred_on": "2026-12-01",
	})
	dataOf(t, code, out, http.StatusCreated)
	code, out = do(t, h, http.MethodPost, "/api/transactions", map[string]string{
		"type": "支出", "amount_yuan": "120.50", "category": "餐饮",
		"note": "聚餐", "occurred_on": "2026-12-02",
	})
	dataOf(t, code, out, http.StatusCreated)

	code, out = do(t, h, http.MethodGet, "/api/dashboard?scene=ledger&month=2026-12", nil)
	dash := dataOf(t, code, out, http.StatusOK)
	if dash["scene"] != "ledger" || dash["month"] != "2026-12" {
		t.Fatalf("汇总页场景或月份不对：%#v", dash)
	}
	kpis, _ := dash["kpis"].([]any)
	if len(kpis) != 4 {
		t.Fatalf("应该有 4 张 KPI 卡，实际 %#v", dash["kpis"])
	}
	trend, _ := dash["trend"].([]any)
	if len(trend) != 31 {
		t.Fatalf("12 月趋势应该有 31 天，实际 %d", len(trend))
	}
	details, _ := dash["details"].([]any)
	if len(details) != 2 {
		t.Fatalf("明细应该有收入和支出两行，实际 %#v", dash["details"])
	}

	// 示例场景不依赖账本，同一个月份每次返回的数字应该一致。
	code, out = do(t, h, http.MethodGet, "/api/dashboard?scene=sales&month=2026-12", nil)
	first := dataOf(t, code, out, http.StatusOK)
	code, out = do(t, h, http.MethodGet, "/api/dashboard?scene=sales&month=2026-12", nil)
	second := dataOf(t, code, out, http.StatusOK)
	firstKPI := first["kpis"].([]any)[0].(map[string]any)
	secondKPI := second["kpis"].([]any)[0].(map[string]any)
	if firstKPI["value"] != secondKPI["value"] {
		t.Fatalf("示例数据应该稳定，实际 %v 和 %v", firstKPI["value"], secondKPI["value"])
	}

	code, out = do(t, h, http.MethodGet, "/api/dashboard?scene=nope&month=2026-12", nil)
	if code != http.StatusBadRequest || out["ok"] != false {
		t.Fatalf("未知场景应该 400，实际 %d %#v", code, out)
	}
}

func TestDashboardPageAndCSV(t *testing.T) {
	h := newEngine(t)

	req := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte(`id="app"`)) {
		t.Fatalf("/dashboard 应该返回 Vue 页面，实际 %d %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/dashboard/export.csv?scene=projects&month=2026-12", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("导出 CSV 应该 200，实际 %d %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Header().Get("Content-Type"), "text/csv") {
		t.Fatalf("CSV 的 Content-Type 不对：%s", rec.Header().Get("Content-Type"))
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("名称")) {
		t.Fatalf("CSV 应该有中文表头，实际 %s", rec.Body.String())
	}
}
