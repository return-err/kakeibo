## 起動方法


## TODO

### Goroutineを用いたCSV一括処理

## NOTE

### `godotenv.Load()` が動かない場合の原因と対処
- **主な原因**: `.env` の配置場所が想定と異なっていたり、`.dockerignore` によって `COPY . .` の際に `.env` がコンテナへコピーされず見つからないケースがあります。
- **対処法**: `docker compose`（`compose.yaml`）の `env_file` で環境変数を渡す形にするのがおすすめです。

### Go の `error` インターフェースについて
- `Error() string` を実装している型は、すべて Go の `error` インターフェースを満たします。

### `var _ domain.EntryRepository = (*EntryRepository)(nil)` の意味
- コンパイル時に `*EntryRepository` が `domain.EntryRepository` を実装しているかチェックするためのイディオムです。
- 実際にメモリを確保せず、`nil` を `*EntryRepository` 型として扱っています。

### `defer` と `t.Cleanup` の実行順
- `defer` はその関数を抜けたタイミングで実行され、`t.Cleanup` はテスト全体の終了後に実行されます。
- 先に `defer` で DB 接続を閉じてしまうと、その後に走る `t.Cleanup` 内で SQL が実行できなくなるため、接続のクローズは `t.Cleanup` 側にまとめるのが安全です。

### SQL の `uuid` 型を Go で扱う際のポイント
- 値が `NULL` でなければ、そのまま `string` に `Scan` できます。
- ただし値が `NULL` のときに普通の `string` へ `Scan` するとエラーになるため、用途に合わせて次のどちらかで対応します。
  - SQL 側で `COALESCE(parent_id::text, '')` として空文字に変換し、`string` で受ける
  - Go 側で `*string` を使い、`NULL` を `nil` として受け取る
