// 月报页：只请求 /api/summary，再把支出和收入拆成左右两列。
(function () {
  const L = window.Ledger;

  function renderGroup(rows, listID, emptyID) {
    const list = document.getElementById(listID);
    list.replaceChildren();
    document.getElementById(emptyID).hidden = rows.length !== 0;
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
      money.textContent = L.cents(row.total_cents) + " · " + row.count + " 笔";
      line.append(name, track, money);
      list.appendChild(line);
    }
  }

  async function load() {
    L.show("alert", "");
    try {
      const data = await L.api("/api/summary?month=" + encodeURIComponent(L.month()));
      document.getElementById("monthLabel").textContent = L.monthLabel(data.month);
      document.getElementById("narrative").textContent =
        L.monthLabel(data.month) +
        "收入 " + L.cents(data.income_cents) +
        "，支出 " + L.cents(data.expense_cents) +
        "，结余 " + L.cents(data.balance_cents) + "。";
      document.getElementById("expenseTotal").textContent = L.cents(data.expense_cents);
      document.getElementById("incomeTotal").textContent = L.cents(data.income_cents);
      const rows = data.by_category || [];
      renderGroup(rows.filter((row) => row.type === "expense"), "expenseList", "expenseEmpty");
      renderGroup(rows.filter((row) => row.type === "income"), "incomeList", "incomeEmpty");
    } catch (err) {
      L.show("alert", err.message);
    }
  }

  L.bindMonth(load);
  load();
})();
