const $ = (id) => document.getElementById(id);
const pad = (n) => String(n).padStart(2, "0");

const now = new Date();
const today = `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`;
let month = today.slice(0, 7); // 表示中の月 "YYYY-MM"
let pickerYear = now.getFullYear();
let accounts = [];
let latest = 0; // 古いレスポンスを無視するための番号

// textContent を使うので、メモに HTML を書かれても実行されない
function el(tag, className, text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}

// "1200.00" → "1,200"（文字列のまま処理して誤差を出さない）
function money(value) {
  const [int, dec = ""] = String(value).split(".");
  const rest = dec.replace(/0+$/, "");
  return int.replace(/\B(?=(\d{3})+$)/g, ",") + (rest ? "." + rest : "");
}

function showError(err, target = $("error")) {
  target.textContent = err ? err.message : "";
  target.hidden = !err;
}

/* ---------- 一覧 ---------- */

async function load() {
  const id = ++latest;
  const [y, m] = month.split("-").map(Number);
  $("label").textContent = `${y}年${m}月`;
  $("date").value = today.startsWith(month) ? today : `${month}-01`;
  $("list").replaceChildren();
  showError(null);
  try {
    const entries = await api.entries(month);
    if (id === latest) render(entries || []);
  } catch (err) {
    if (id === latest) showError(err);
  }
}

function render(entries) {
  const visible = entries
    .filter((e) => e.status !== "VOID")
    .sort((a, b) => b.transaction_date.localeCompare(a.transaction_date));

  const items = [];
  let day = "";
  for (const entry of visible) {
    const date = entry.transaction_date.slice(0, 10);
    if (date !== day) {
      day = date;
      items.push(
        el("li", "day", `${Number(date.slice(5, 7))}/${Number(date.slice(8))}`),
      );
    }
    items.push(row(entry));
  }
  if (!items.length) items.push(el("li", "empty", "記録なし"));
  $("list").replaceChildren(...items);
}

function row(entry) {
  const debit = entry.lines.filter((l) => Number(l.debit) > 0); // どこへ
  const credit = entry.lines.filter((l) => Number(l.credit) > 0); // どこから
  const names = (lines) => lines.map((l) => l.account_name).join("・");
  const total =
    debit.length === 1
      ? debit[0].debit
      : debit.reduce((sum, l) => sum + Number(l.debit), 0);

  const li = el("li", "row");
  const main = el("button", "row-main");
  main.append(
    el("span", "route", `${names(credit)} → ${names(debit)}`),
    el("span", "memo", entry.description),
    el("span", "amount", `¥${money(total)}`),
  );
  const del = el("button", "void", "取消");
  del.hidden = true;
  main.onclick = () => (del.hidden = !del.hidden);
  del.onclick = async () => {
    if (!confirm(`「${entry.description}」を取り消しますか？`)) return;
    try {
      await api.voidEntry(entry.id);
      await load();
    } catch (err) {
      showError(err);
    }
  };
  li.append(main, del);
  return li;
}

/* ---------- 科目 ---------- */

const findAccount = (value) => accounts.find((a) => String(a.id) === value);

function fillSelect(select, placeholder, value) {
  const groups = new Map(); // 親科目ごとにまとめる
  for (const a of accounts.filter((a) => a.selectable)) {
    const parent = accounts.find((p) => p.id === a.parent_id);
    const title = parent ? parent.name : "基本科目";
    if (!groups.has(title)) {
      const group = el("optgroup");
      group.label = title;
      groups.set(title, group);
    }
    groups.get(title).append(new Option(a.name, a.id));
  }
  select.replaceChildren(new Option(placeholder, ""), ...groups.values());
  select.value = findAccount(value)?.selectable ? value : "";
}

async function loadAccounts() {
  try {
    accounts = await api.accounts();
    fillSelect($("from"), "どこから", $("from").value || readLastFrom());
    fillSelect($("to"), "どこへ", $("to").value);
    $("parent").replaceChildren(
      new Option("親科目", ""),
      ...accounts.map((a) => new Option(`${a.code} ${a.name}`, a.id)),
    );
  } catch (err) {
    showError(err);
  }
}

// 前回の「どこから」を覚えておく
function readLastFrom() {
  try {
    return localStorage.getItem("from") || "";
  } catch {
    return "";
  }
}
function saveLastFrom(value) {
  try {
    localStorage.setItem("from", value);
  } catch {
    /* 保存できなくても動く */
  }
}

/* ---------- 入力 ---------- */

function setOpen(open) {
  document.body.classList.toggle("open", open);
  $("fab").textContent = open ? "×" : "+";
  $("fab").setAttribute("aria-expanded", open);
}
$("fab").onclick = () => setOpen(!document.body.classList.contains("open"));

$("entry").onsubmit = async (event) => {
  event.preventDefault();
  const from = findAccount($("from").value);
  const to = findAccount($("to").value);
  // 全角数字とカンマを直す
  const amount = $("amount").value.normalize("NFKC").replace(/[,\s]/g, "");
  if (!/^\d+(\.\d+)?$/.test(amount) || Number(amount) <= 0)
    return showError(new Error("金額を確認してください"));
  if (from.id === to.id) return showError(new Error("同じ科目は選べません"));

  const button = event.submitter;
  if (button) button.disabled = true; // 二重送信を防ぐ
  showError(null);
  try {
    await api.transfer({
      transaction_date: $("date").value,
      description: $("memo").value.trim() || to.name, // 空欄なら「どこへ」の名前
      from_account_id: from.id,
      to_account_id: to.id,
      amount,
    });
    saveLastFrom(String(from.id));
    month = $("date").value.slice(0, 7);
    $("amount").value = $("memo").value = $("to").value = "";
    setOpen(false);
    await load();
  } catch (err) {
    showError(err);
  } finally {
    if (button) button.disabled = false;
  }
};

$("add-account").onclick = () => {
  showError(null, $("account-error"));
  $("account-dialog").showModal();
};
$("account-cancel").onclick = () => $("account-dialog").close();
$("account-form").onsubmit = async (event) => {
  event.preventDefault();
  const name = $("name").value.trim();
  if (!name) return;
  try {
    await api.addAccount({
      parent_id: findAccount($("parent").value).id,
      name,
    });
    $("name").value = "";
    $("account-dialog").close();
    await loadAccounts();
  } catch (err) {
    showError(err, $("account-error"));
  }
};

/* ---------- 月の切り替え ---------- */

function moveMonth(step) {
  const [y, m] = month.split("-").map(Number);
  const d = new Date(y, m - 1 + step, 1);
  month = `${d.getFullYear()}-${pad(d.getMonth() + 1)}`;
  load();
}
$("prev").onclick = () => moveMonth(-1);
$("next").onclick = () => moveMonth(1);

function renderPicker() {
  $("year").textContent = `${pickerYear}年`;
  $("months").replaceChildren(
    ...Array.from({ length: 12 }, (_, i) => {
      const value = `${pickerYear}-${pad(i + 1)}`;
      const button = el(
        "button",
        value === month ? "current" : "",
        `${i + 1}月`,
      );
      button.onclick = () => {
        month = value;
        $("month-dialog").close();
        load();
      };
      return button;
    }),
  );
}
$("label").onclick = () => {
  pickerYear = Number(month.slice(0, 4));
  renderPicker();
  $("month-dialog").showModal();
};
$("year-prev").onclick = () => {
  pickerYear--;
  renderPicker();
};
$("year-next").onclick = () => {
  pickerYear++;
  renderPicker();
};

load();
loadAccounts();
