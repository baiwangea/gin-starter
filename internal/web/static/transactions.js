// 明细页：按当前月份、类型和备注向 /api/transactions 要一页数据，再画成一行一行。
// 删除分两下：先出现「确认删除」，再发 DELETE。避免手滑删掉。
(function () {
  const L = window.Ledger;
  const pageSize = 8;
  let page = 1;

  function render(data) {
    const list = document.getElementById("list");
    list.replaceChildren();
    const items = data.items || [];
    document.getElementById("empty").hidden = items.length !== 0;
    document.getElementById("emptyNew").href = L.href("/transactions/new");

    for (const item of items) {
      const ops = document.createElement("div");
      ops.className = "ops";
      const edit = document.createElement("a");
      edit.className = "text";
      edit.href = L.href("/transactions/" + item.id + "/edit");
      edit.textContent = "修改";
      const del = document.createElement("button");
      del.type = "button";
      del.className = "text danger";
      del.textContent = "删除";
      del.addEventListener("click", () => askDelete(ops, item, del));
      ops.append(edit, del);
      list.appendChild(L.row(item, () => ops));
    }

    const pages = Math.max(1, Math.ceil(data.total / pageSize));
    document.getElementById("pageLabel").textContent = "第 " + page + " / " + pages + " 页，共 " + data.total + " 笔";
    document.getElementById("prev").disabled = page <= 1;
    document.getElementById("next").disabled = page * pageSize >= data.total;
  }

  function askDelete(ops, item, del) {
    const box = document.createElement("span");
    box.className = "confirm";
    const yes = document.createElement("button");
    yes.type = "button";
    yes.className = "text danger";
    yes.textContent = "确认删除";
    const no = document.createElement("button");
    no.type = "button";
    no.className = "text";
    no.textContent = "取消";
    no.addEventListener("click", () => box.replaceWith(del));
    yes.addEventListener("click", async () => {
      yes.disabled = true;
      try {
        await L.api("/api/transactions/" + item.id, { method: "DELETE" });
        L.show("status", "已删除");
        await load();
      } catch (err) {
        L.show("alert", err.message);
        box.replaceWith(del);
      }
    });
    box.append(yes, no);
    del.replaceWith(box);
  }

  async function load() {
    L.show("alert", "");
    const range = L.monthRange(L.month());
    const params = new URLSearchParams({
      from: range.from,
      to: range.to,
      page: String(page),
      page_size: String(pageSize),
    });
    const type = document.getElementById("filterType").value;
    const keyword = document.getElementById("keyword").value.trim();
    if (type) params.set("type", type);
    if (keyword) params.set("q", keyword);
    try {
      const data = await L.api("/api/transactions?" + params.toString());
      if ((data.items || []).length === 0 && page > 1) {
        page -= 1;
        return load();
      }
      render(data);
    } catch (err) {
      L.show("alert", err.message);
    }
  }

  L.bindMonth(() => {
    page = 1;
    load();
  });

  document.getElementById("filterForm").addEventListener("submit", (event) => {
    event.preventDefault();
    page = 1;
    L.show("status", "");
    load();
  });
  document.getElementById("prev").addEventListener("click", () => {
    if (page <= 1) return;
    page -= 1;
    load();
  });
  document.getElementById("next").addEventListener("click", () => {
    page += 1;
    load();
  });

  load();
})();
