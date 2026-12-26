## 起動手順

### 前提条件

- Docker
- Docker Compose

### 環境変数の設定

`.env.example` をコピーして `.env` を作成してください。

```bash
cp .env.example .env
```

必要な環境変数を設定してください。

### アプリケーションの起動

```bash
docker compose up --build
```


### アプリケーションの停止

```bash
docker compose down
```

---

## 今後の開発予定

### CSV一括インポート

- [ ] CSVファイルの読み込み
- [ ] CSVの形式・カラムの検証
- [ ] goroutineを用いたWorker Poolによる並列処理
- [ ] Contextによる処理のキャンセル
- [ ] インポート結果とエラーの管理
- [ ] 重複データの検出
- [ ] インポート前のプレビューと確認