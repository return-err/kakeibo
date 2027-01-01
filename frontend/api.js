// バックエンドとの通信はこのファイルだけ
async function request(method, path, body) {
  const options = { method };
  if (body !== undefined) {
    options.headers = { 'Content-Type': 'application/json' };
    options.body = JSON.stringify(body);
  }
  const res = await fetch(path, options);
  // エラーの形式は未確認なので、本文をそのまま表示する
  if (!res.ok) throw new Error(`${res.status} ${await res.text()}`);
  return res;
}

const api = {
  entries: async (month) => (await request('GET', `/api/journal-entries?month=${month}`)).json(),
  accounts: async () => (await request('GET', '/api/accounts')).json(),
  addAccount: (data) => request('POST', '/api/accounts', data),
  transfer: (data) => request('POST', '/api/transfer', data),
  voidEntry: (id) => request('POST', `/api/journal-entry/${encodeURIComponent(id)}/void`),
};
