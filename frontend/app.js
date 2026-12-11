import { listExpenses, createExpense, deleteExpense, getSummary } from "./api.js";

const $ = (id) => document.getElementById(id);
const form = $("form");
const listEl = $("list");
const errorEl = $("error");
const totalEl = $("total");

const yen = (n) => `${n.toLocaleString("ja-JP")} 円`;

function today() {
  return new Date().toLocaleDateString("sv-SE");
}

function currentMonth() {
  return $("month").value || today().slice(0, 7);
}

function showError(err) {
  errorEl.textContent = err.message;
}

function render(items) {
  listEl.replaceChildren();

  if (items.length === 0) {
    totalEl.textContent = "この月の支出はまだありません";
    return;
  }

  let total = 0;
  for (const e of items) {
    total += e.amount;

    const li = document.createElement("li");
    const text = document.createElement("span");
    text.textContent = `${e.date}　${e.category}　${yen(e.amount)}`;

    const btn = document.createElement("button");
    btn.textContent = "削除";
    btn.addEventListener("click", () => remove(e.id));

    li.append(text, btn);
    listEl.append(li);
  }
  totalEl.textContent = `合計：${yen(total)}`;
}

function renderSummary(s) {
  const list = $("summary-list");
  list.replaceChildren();

  if (!s || !("by_category" in s)) {
    throw new Error("サマリーの形式が想定と異なります（by_category がありません）");
  }
  const cats = s.by_category ?? [];

  if (cats.length === 0) {
    $("summary-total").textContent = "この月の支出はまだありません";
    return;
  }
  $("summary-total").textContent = `合計：${yen(s.total)}`;

  const max = Math.max(...cats.map((c) => c.total)) || 1;
  for (const c of cats) {
    const li = document.createElement("li");

    const label = document.createElement("span");
    label.textContent = `${c.category}　${yen(c.total)}`;

    const bar = document.createElement("div");
    bar.className = "bar";
    bar.style.width = `${(c.total / max) * 100}%`;

    li.append(label, bar);
    list.append(li);
  }
}

async function refresh() {
  try {
    const month = currentMonth();
    const [items, summary] = await Promise.all([listExpenses(), getSummary(month)]);

    const monthItems = (items ?? [])
      .filter((e) => e.date.startsWith(month))
      .sort((a, b) => b.date.localeCompare(a.date) || b.id - a.id);

    render(monthItems);
    renderSummary(summary);
    errorEl.textContent = "";
  } catch (err) {
    showError(err);
  }
}

async function remove(id) {
  try {
    await deleteExpense(id);
    await refresh();
  } catch (err) {
    showError(err);
  }
}

form.addEventListener("submit", async (ev) => {
  ev.preventDefault();
  try {
    await createExpense({
      amount: Number($("amount").value),
      category: $("category").value.trim() || "未分類",
      date: $("date").value || today(),
    });
    form.reset();
    $("date").value = today();
    await refresh();
  } catch (err) {
    showError(err);
  }
});

$("date").value = today();
$("month").value = today().slice(0, 7);
$("month").addEventListener("change", refresh);
refresh();