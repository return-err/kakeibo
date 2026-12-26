// $('from') は document.getElementById('from') の省略形
const $ = (id) => document.getElementById(id);

// 画面に出す名前。勘定科目の名前をそのまま見せたくないものだけ書き換える。
const LABELS = { 'クレジットカード未払': 'クレジットカード', '元入金': 'はじめの残高' };
const label = (name) => LABELS[name] ?? name;

// どのメニューに、どの種類の科目を出すか
const FROM_GROUPS = [['ASSET', 'お金'], ['LIABILITY', 'カード'], ['REVENUE', '収入'], ['EQUITY', 'その他']];
const TO_GROUPS = [['EXPENSE', '支出'], ['ASSET', 'お金'], ['LIABILITY', 'カードの支払い'], ['EQUITY', 'その他']];

// API を呼ぶ共通の関数。エラーなら例外にする。
async function api(path, options) {
  const res = await fetch('/api' + path, options);
  if (res.status === 204) return null; // 返す中身がない
  const body = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(body.error ?? `エラー (${res.status})`);
  return body;
}

function showMessage(text, isError = false) {
  $('message').textContent = text;
  $('message').className = isError ? 'error' : '';
}

function fillSelect(select, groups, accounts, placeholder) {
  select.replaceChildren(new Option(placeholder, ''));
  for (const [type, title] of groups) {
    const items = accounts.filter((a) => a.type === type && a.selectable);
    if (items.length === 0) continue;
    const group = document.createElement('optgroup');
    group.label = title;
    for (const a of items) group.append(new Option(label(a.name), a.id));
    select.append(group);
  }
}

async function loadAccounts() {
  const accounts = await api('/accounts');
  fillSelect($('from'), FROM_GROUPS, accounts, 'どこから');
  fillSelect($('to'), TO_GROUPS, accounts, 'どこへ');
}

// タグを作る。textContent を使うので、メモに <script> と書かれても実行されない。
function el(tag, className, text) {
  const node = document.createElement(tag);
  node.className = className;
  node.textContent = text;
  return node;
}

function renderEntry(entry) {
  // 貸方（credit）が「どこから」、借方（debit）が「どこへ」
  const names = (side) => entry.lines.filter((l) => Number(l[side]) > 0).map((l) => label(l.account_name)).join('・');
  const from = names('credit');
  const to = names('debit');
  const total = entry.lines.reduce((sum, l) => sum + Number(l.debit), 0);
  const memo = entry.description === to ? '' : `　${entry.description}`;

  const li = el('li', entry.status === 'VOID' ? 'void' : '', '');
  li.append(
    el('span', 'title', `${from} → ${to}`),
    el('span', 'amount', `¥${total.toLocaleString('ja-JP')}`),
  );
  if (entry.status !== 'VOID') {
    const button = el('button', '', '取消');
    button.addEventListener('click', () => voidEntry(entry.id));
    li.append(button);
  }
  li.append(el('span', 'sub', entry.transaction_date + memo));
  return li;
}

async function loadEntries() {
  const entries = await api(`/journal-entries?month=${$('month').value}`);
  $('list').replaceChildren(...entries.map(renderEntry));
}

async function voidEntry(id) {
  if (!confirm('この記録を取り消しますか？')) return;
  try {
    await api(`/journal-entry/${id}/void`, { method: 'POST' });
    showMessage('取り消しました');
    await loadEntries();
  } catch (err) {
    showMessage(err.message, true);
  }
}

$('form').addEventListener('submit', async (event) => {
  event.preventDefault(); // ページの再読み込みを止める
  if ($('from').value === $('to').value) {
    showMessage('「どこから」と「どこへ」は別のものを選んでください', true);
    return;
  }
  $('submit').disabled = true; // 二重登録を防ぐ

  const toName = $('to').selectedOptions[0].text;
  try {
    await api('/transfer', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        transaction_date: $('date').value,
        description: $('memo').value.trim() || toName, // メモが空なら行き先の名前
        from_account_id: $('from').value,
        to_account_id: $('to').value,
        amount: $('amount').value,
      }),
    });
    $('amount').value = '';
    $('memo').value = '';
    $('month').value = $('date').value.slice(0, 7); // 記録した月を表示
    showMessage('記録しました');
    await loadEntries();
  } catch (err) {
    showMessage(err.message, true);
  } finally {
    $('submit').disabled = false;
  }
});

$('month').addEventListener('change', () => loadEntries().catch((err) => showMessage(err.message, true)));

// 今日の日付（端末の時刻）。toISOString() は UTC なので、日本の朝は前日になってしまう。
const now = new Date();
const pad = (n) => String(n).padStart(2, '0');
$('date').value = `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`;
$('month').value = $('date').value.slice(0, 7);

Promise.all([loadAccounts(), loadEntries()]).catch((err) => showMessage(err.message, true));
