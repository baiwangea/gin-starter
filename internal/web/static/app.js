// 各页面共用的小工具。页面自己的脚本（overview.js 等）只负责填自己那一块页面。
//
// 最外面的 (function () { ... })() 叫立即执行函数：里面的变量不会跑到全局，
// 只把最后的 window.Ledger 交出去。别的脚本通过 Ledger.api、Ledger.month 使用这里的函数。
//
// api() 负责请求 /api。成功时接口是 {"ok":true,"data":...}，这里只把 data 交回去。
// 失败时 throw，调用方用 try/catch 把 error 里的中文显示到页面上。
(function () {
  function pad(n) {
    return String(n).padStart(2, "0");
  }

  function currentMonth() {
    const d = new Date();
    return d.getFullYear() + "-" + pad(d.getMonth() + 1);
  }

  function today() {
    const d = new Date();
    return d.getFullYear() + "-" + pad(d.getMonth() + 1) + "-" + pad(d.getDate());
  }

  // 地址栏里的 ?month=2026-12 优先，这样从概览点进明细还是同一个月。
  function month() {
    const input = document.getElementById("month");
    if (input && /^\d{4}-\d{2}$/.test(input.value)) return input.value;
    const q = new URLSearchParams(location.search).get("month");
    if (/^\d{4}-\d{2}$/.test(q || "")) return q;
    return currentMonth();
  }

  function monthLabel(ym) {
    const [y, m] = ym.split("-");
    return y + "年" + Number(m) + "月";
  }

  // 列表接口的 to 包含当天，所以结束日是本月最后一天。
  function monthRange(ym) {
    const [y, m] = ym.split("-").map(Number);
    const last = new Date(y, m, 0).getDate();
    const mm = pad(m);
    return { from: y + "-" + mm + "-01", to: y + "-" + mm + "-" + pad(last) };
  }

  // 用「分」显示，避免在页面里做小数加减。
  function cents(value) {
    const neg = value < 0;
    const v = Math.abs(value);
    const text = Math.floor(v / 100).toLocaleString("zh-CN") + "." + String(v % 100).padStart(2, "0");
    return (neg ? "-" : "") + text;
  }

  function href(path) {
    const u = new URL(path, location.origin);
    if (!u.searchParams.has("month")) u.searchParams.set("month", month());
    return u.pathname + "?" + u.searchParams.toString();
  }

  function paintNav() {
    document.querySelectorAll("[data-nav]").forEach((a) => {
      a.href = href(a.getAttribute("data-nav"));
    });
  }

  // 月份一改，就写进地址栏，再通知当前页面重新拉数据。
  function bindMonth(onChange) {
    const input = document.getElementById("month");
    paintNav();
    if (!input) return month();
    const fromQuery = new URLSearchParams(location.search).get("month");
    input.value = /^\d{4}-\d{2}$/.test(fromQuery || "") ? fromQuery : currentMonth();
    input.addEventListener("change", () => {
      const url = new URL(location.href);
      url.searchParams.set("month", input.value);
      history.replaceState(null, "", url.pathname + "?" + url.searchParams.toString());
      paintNav();
      if (onChange) onChange(input.value);
    });
    return input.value;
  }

  async function api(path, options) {
    let res;
    try {
      res = await fetch(path, options);
    } catch (err) {
      throw new Error("网络异常，确认服务已经启动");
    }
    const text = await res.text();
    let body = {};
    try {
      body = JSON.parse(text);
    } catch (err) {
      throw new Error("接口没有返回 JSON");
    }
    if (!res.ok || body.ok === false) throw new Error(body.error || "请求失败");
    return body.data;
  }

  function show(id, message) {
    const el = document.getElementById(id);
    if (!el) return;
    el.hidden = !message;
    el.textContent = message || "";
  }

  function row(item, withOps) {
    const line = document.createElement("div");
    line.className = "row";

    const when = document.createElement("div");
    when.className = "when";
    when.textContent = item.occurred_on;

    const what = document.createElement("div");
    what.className = "what";
    const tag = document.createElement("span");
    tag.className = "tag " + (item.type === "income" ? "in" : "out");
    tag.textContent = item.type_label;
    const cat = document.createElement("span");
    cat.textContent = item.category;
    const note = document.createElement("span");
    note.className = "note";
    note.textContent = item.note || "";
    what.append(tag, cat, note);

    const amt = document.createElement("div");
    amt.className = "amt " + (item.type === "income" ? "pos" : "neg");
    const sign = item.type === "income" ? "+" : "−";
    amt.textContent = sign + cents(item.amount_cents);

    line.append(when, what, amt);
    if (withOps) line.append(withOps(item));
    return line;
  }

  document.addEventListener("DOMContentLoaded", paintNav);

  window.Ledger = {
    api: api,
    bindMonth: bindMonth,
    cents: cents,
    href: href,
    month: month,
    monthLabel: monthLabel,
    monthRange: monthRange,
    paintNav: paintNav,
    row: row,
    show: show,
    today: today,
  };
})();
