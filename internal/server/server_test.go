package server_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"pocket-ledger/internal/server"
	"pocket-ledger/internal/store"

	"github.com/gin-gonic/gin"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}

func newEngine(t *testing.T) http.Handler {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "ledger.db"))
	if err != nil {
		t.Fatalf("打开数据库：%v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return server.New(db, server.Options{AccessLog: true})
}

func do(t *testing.T, h http.Handler, method, path string, payload any) (int, map[string]any) {
	t.Helper()
	var body *bytes.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		body = bytes.NewReader(raw)
	} else {
		body = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, body)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("status=%d body=%s err=%v", rec.Code, rec.Body.String(), err)
	}
	if rec.Header().Get("X-Request-ID") == "" {
		t.Fatal("响应应该带 X-Request-ID")
	}
	return rec.Code, out
}

func dataOf(t *testing.T, code int, out map[string]any, want int) map[string]any {
	t.Helper()
	if code != want || out["ok"] != true {
		t.Fatalf("期望 HTTP %d 且 ok=true，实际 %d %#v", want, code, out)
	}
	data, _ := out["data"].(map[string]any)
	if data == nil {
		t.Fatalf("缺少 data：%#v", out)
	}
	return data
}

func TestLedgerFlow(t *testing.T) {
	h := newEngine(t)

	code, out := do(t, h, http.MethodGet, "/health", nil)
	if code != http.StatusOK || out["ok"] != true {
		t.Fatalf("健康检查失败：%d %#v", code, out)
	}

	code, out = do(t, h, http.MethodGet, "/api/categories", nil)
	cats := dataOf(t, code, out, http.StatusOK)
	expense, _ := cats["expense"].([]any)
	if len(expense) == 0 {
		t.Fatal("支出分类不应该为空")
	}

	code, out = do(t, h, http.MethodGet, "/api/transactions", nil)
	page := dataOf(t, code, out, http.StatusOK)
	items, ok := page["items"].([]any)
	if !ok || len(items) != 0 || page["total"].(float64) != 0 {
		t.Fatalf("空账本应该返回空数组，实际 %#v", page)
	}

	code, out = do(t, h, http.MethodPost, "/api/transactions", map[string]string{
		"type":        "expense",
		"amount_yuan": "12.345",
		"category":    "餐饮",
		"occurred_on": "2026-12-13",
	})
	if code != http.StatusBadRequest || out["ok"] != false {
		t.Fatalf("超过两位小数应该 400，实际 %d %#v", code, out)
	}

	code, out = do(t, h, http.MethodPost, "/api/transactions", map[string]string{
		"type":        "支出",
		"amount_yuan": "40",
		"category":    "餐饮",
		"note":        "测试午餐",
		"occurred_on": "2026-12-02",
	})
	food := dataOf(t, code, out, http.StatusCreated)
	if food["amount_yuan"] != "40.00" || food["type"] != "expense" {
		t.Fatalf("创建结果不对：%#v", food)
	}
	id := int(food["id"].(float64))

	code, out = do(t, h, http.MethodPost, "/api/transactions", map[string]string{
		"type":        "expense",
		"amount_yuan": "10",
		"category":    "餐饮",
		"note":        "咖啡",
		"occurred_on": "2026-12-03",
	})
	dataOf(t, code, out, http.StatusCreated)

	code, out = do(t, h, http.MethodPost, "/api/transactions", map[string]string{
		"type":        "收入",
		"amount_yuan": "100.00",
		"category":    "工资",
		"note":        "测试工资",
		"occurred_on": "2026-12-01",
	})
	dataOf(t, code, out, http.StatusCreated)

	// 11 月的一笔不应该进 12 月汇总。
	code, out = do(t, h, http.MethodPost, "/api/transactions", map[string]string{
		"type":        "expense",
		"amount_yuan": "9.00",
		"category":    "交通",
		"note":        "上月地铁",
		"occurred_on": "2026-11-30",
	})
	dataOf(t, code, out, http.StatusCreated)

	query := url.Values{}
	query.Set("from", "2026-12-01")
	query.Set("to", "2026-12-31")
	query.Set("q", "午餐")
	code, out = do(t, h, http.MethodGet, "/api/transactions?"+query.Encode(), nil)
	page = dataOf(t, code, out, http.StatusOK)
	items = page["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("关键字应该只命中午餐，实际 %#v", page)
	}

	code, out = do(t, h, http.MethodGet, "/api/summary?month=2026-12", nil)
	sum := dataOf(t, code, out, http.StatusOK)
	if sum["income_yuan"] != "100.00" || sum["expense_yuan"] != "50.00" || sum["balance_yuan"] != "50.00" {
		t.Fatalf("12 月汇总不对：%#v", sum)
	}

	code, out = do(t, h, http.MethodPut, "/api/transactions/"+strconv.Itoa(id), map[string]string{
		"type":        "expense",
		"amount_yuan": "45.50",
		"category":    "餐饮",
		"note":        "测试午餐加菜",
		"occurred_on": "2026-12-02",
	})
	updated := dataOf(t, code, out, http.StatusOK)
	if updated["amount_yuan"] != "45.50" {
		t.Fatalf("修改没生效：%#v", updated)
	}

	code, out = do(t, h, http.MethodDelete, "/api/transactions/"+strconv.Itoa(id), nil)
	dataOf(t, code, out, http.StatusOK)

	code, out = do(t, h, http.MethodGet, "/api/transactions/"+strconv.Itoa(id), nil)
	if code != http.StatusNotFound || out["ok"] != false {
		t.Fatalf("删除后应该 404，实际 %d %#v", code, out)
	}

}

func TestPages(t *testing.T) {
	h := newEngine(t)
	// 全部页面都是 Vue 单页应用，服务端返回同一份 index.html，
	// 具体显示哪一页由 Vue 路由决定。写错的地址带 404 状态码，
	// Vue 会显示「没有这个页面」。
	pages := []struct {
		path string
		text string
		code int
	}{
		{path: "/", text: `id="app"`, code: http.StatusOK},
		{path: "/transactions", text: `id="app"`, code: http.StatusOK},
		{path: "/transactions/new", text: `id="app"`, code: http.StatusOK},
		{path: "/transactions/3/edit", text: `id="app"`, code: http.StatusOK},
		{path: "/summary", text: `id="app"`, code: http.StatusOK},
		{path: "/dashboard", text: `id="app"`, code: http.StatusOK},
		{path: "/no-such", text: `id="app"`, code: http.StatusNotFound},
		{path: "/transactions/abc/edit", text: `id="app"`, code: http.StatusNotFound},
	}
	for _, page := range pages {
		req := httptest.NewRequest(http.MethodGet, page.path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != page.code || !bytes.Contains(rec.Body.Bytes(), []byte(page.text)) {
			t.Fatalf("%s 期望 %d 且包含 %s，实际 %d %s", page.path, page.code, page.text, rec.Code, rec.Body.String())
		}
	}
}
