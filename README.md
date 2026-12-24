## 起動方法


## TODO


## NOTE

### `godotenv.Load()` が動作しない場合の原因と対処
- **原因の可能性**: `Dockerfile` と `.env` ファイルの配置パスが異なる場合や、`.dockerignore` 等により `COPY . .` で `.env` がコンテナ内にコピーされていない場合、`godotenv.Load()` が失敗することがあります。
- **対処法**: `docker compose`（`compose.yaml`）側で `env_file` を指定して環境変数を注入してください。

### Go の `error` インターフェースについて
- `Error() string` メソッドを実装していれば、その型は Go の `error` インターフェースを満たします。

### var _ domain.EntryRepository = (*EntryRepository)(nil)
- domain.EntryRepository 型の変数を定義します，nilを*EntryRepository型に変化して与えます。

### defer t.Cleanup実行順番
- deferは関数終了後に実行されます、t.Cleanupはテスト完了後に実行されるため、deferで接続閉じるあとt.Cleanupで正常にSQL実行できません。そのため、t.Cleanupを利用して中で接続を切断すべきでございます。