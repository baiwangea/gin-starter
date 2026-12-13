// 记一笔 / 修改一笔共用这一页。
// body 上的 data-id 来自服务器模板：新建是 0，修改是那条账的 id。
// 提交时 POST 是新建，PUT 是修改。字段名要和 Go 结构体的 json 标签一致。
(function () {
  const L = window.Ledger;
  const editID = Number(document.body.dataset.id || "0");
  let categories = { expense: [], income: [] };

  function currentType() {
    const picked = document.querySelector('input[name="type"]:checked');
    return picked ? picked.value : "expense";
  }

  function fillCategories(selected) {
    const list = categories[currentType()] || [];
    const sel = document.getElementById("category");
    sel.replaceChildren();
    for (const name of list) {
      const opt = document.createElement("option");
      opt.value = name;
      opt.textContent = name;
      sel.appendChild(opt);
    }
    if (selected && list.includes(selected)) sel.value = selected;
  }

  function defaultDate() {
    const ym = L.month();
    const day = L.today();
    return day.startsWith(ym) ? day : ym + "-01";
  }

  async function loadExisting() {
    const item = await L.api("/api/transactions/" + editID);
    document.querySelector('input[name="type"][value="' + item.type + '"]').checked = true;
    fillCategories(item.category);
    document.getElementById("amount").value = item.amount_yuan;
    document.getElementById("note").value = item.note;
    document.getElementById("date").value = item.occurred_on;
  }

  document.querySelectorAll('input[name="type"]').forEach((el) => {
    el.addEventListener("change", () => fillCategories());
  });

  document.getElementById("entryForm").addEventListener("submit", async (event) => {
    event.preventDefault();
    const payload = {
      type: currentType(),
      amount_yuan: document.getElementById("amount").value.trim(),
      category: document.getElementById("category").value,
      note: document.getElementById("note").value.trim(),
      occurred_on: document.getElementById("date").value,
    };
    const button = document.getElementById("submit");
    try {
      button.disabled = true;
      const path = editID ? "/api/transactions/" + editID : "/api/transactions";
      await L.api(path, {
        method: editID ? "PUT" : "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(payload),
      });
      location.href = "/transactions?month=" + encodeURIComponent(payload.occurred_on.slice(0, 7));
    } catch (err) {
      L.show("alert", err.message);
      button.disabled = false;
    }
  });

  async function init() {
    try {
      categories = await L.api("/api/categories");
      fillCategories();
      if (editID) await loadExisting();
      else document.getElementById("date").value = defaultDate();
    } catch (err) {
      L.show("alert", err.message);
    }
  }

  init();
})();
