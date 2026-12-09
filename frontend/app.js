import { listExpenses, createExpense, deleteExpense } from "./api.js";

const $ = (id) => document.getElementById(id);
const form = $("form");
const listEl = $("list");
const errorEl = $("error");
const totalEl = $("total");

function today() {
  return new Date().toLocaleDateString("sv-SE");
}

function render(items) {
  listEl.replaceChildren();
  let total = 0;

  for (const e of items) {
    total += e.amount;

    const li = document.createElement("li");
    const text = document.createElement("span");
    text.textContent = `${e.date}　${e.category}　${e.amount.toLocaleString()} 円`;

    const btn = document.createElement("button");
    btn.textContent = "削除";
    btn.addEventListener("click", () => remove(e.id));

    li.append(text, btn);
    listEl.append(li);
  }
  totalEl.textContent = `合計：${total.toLocaleString()} 円`;
}

async function refresh() {
  try {
    render(await listExpenses());
    errorEl.textContent = "";
  } catch (err) {
    errorEl.textContent = err.message;
  }
}

async function remove(id) {
  try {
    await deleteExpense(id);
    await refresh();
  } catch (err) {
    errorEl.textContent = err.message;
  }
}

form.addEventListener("submit", async (ev) => {
  ev.preventDefault();   // 阻止表單預設的整頁提交
  try {
    await createExpense({
      amount: Number($("amount").value),
      category: $("category").value.trim(),
      date: $("date").value,
    });
    form.reset();
    $("date").value = today();
    await refresh();
  } catch (err) {
    errorEl.textContent = err.message;
  }
});

$("date").value = today();
refresh();
