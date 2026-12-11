const BASE = "/api";

async function request(path, options) {
  const res = await fetch(BASE + path, options);

  if (!res.ok) {
    let msg = await res.text();
    try { msg = JSON.parse(msg).error ?? msg; } catch {}
    throw new Error(msg || res.statusText);
  }
  if (res.status === 204) return null;   // DELETE nothing
  return res.json();
}

export function listExpenses() {
  return request("/expenses");
}

export function createExpense(expense) {
  return request("/expenses", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(expense),
  });
}

export function deleteExpense(id) {
  return request(`/expenses/${id}`, { method: "DELETE" });
}

export function getSummary(month) {
  return request(`/summary?month=${encodeURIComponent(month)}`)
}