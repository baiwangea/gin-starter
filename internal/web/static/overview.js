// 概览页：同时请求月汇总和最近 5 笔，填进页面上已有的空位子。
// 元素用 id 找，例如 getElementById("balance") 对应 HTML 里的 id="balance"。
(function () {
  const L = window.Ledger;

  function renderSummary(data) {
    document.getElementById("monthLabel").textContent = L.monthLabel(data.month);
    document.getElementById("income").textContent = L.cents(data.income_cents);
    document.getElementById("expense").textContent = L.cents(data.expense_cents);
    const balance = document.getElementById("balance");
    balance.textContent = L.cents(data.balance_cents);
    balance.className = data.balance_cents < 0 ? "neg" : "pos";

    const bars = document.getElementById("bars");
    bars.replaceChildren();
    const rows = data.by_category || [];
    document.getElementById("barsEmpty").hidden = rows.length !== 0;
    const max = rows.reduce((n, row) => Math.max(n, row.total_cents), 0);
    for (const row of rows) {
      const line = document.createElement("div");
      line.className = "bar";
      const name = document.createElement("span");
      name.textContent = row.category;
      const track = document.createElement("span");
      track.className = "track";
      const fill = document.createElement("i");
      if (row.type === "income") fill.className = "in";
      const width = max === 0 ? 0 : Math.max(4, Math.round((row.total_cents / max) * 100));
      fill.style.width = width + "%";
      track.appendChild(fill);
      const money = document.createElement("span");
      money.textContent = L.cents(row.total_cents);
      line.append(name, track, money);
      bars.appendChild(line);
    }
  }

  function renderRecent(data) {
    const list = document.getElementById("recent");
    list.replaceChildren();
    const items = data.items || [];
    document.getElementById("recentEmpty").hidden = items.length !== 0;
    for (const item of items) {
      const ops = document.createElement("a");
      ops.className = "text";
      ops.href = L.href("/transactions/" + item.id + "/edit");
      ops.textContent = "修改";
      list.appendChild(L.row(item, () => ops));
    }
  }

  async function load() {
    L.show("alert", "");
    const ym = L.month();
    const range = L.monthRange(ym);
    const params = new URLSearchParams({
      from: range.from,
      to: range.to,
      page: "1",
      page_size: "5",
    });
    try {
      const [summary, recent] = await Promise.all([
        L.api("/api/summary?month=" + encodeURIComponent(ym)),
        L.api("/api/transactions?" + params.toString()),
      ]);
      renderSummary(summary);
      renderRecent(recent);
    } catch (err) {
      L.show("alert", err.message);
    }
  }

  L.bindMonth(load);
  load();
})();
