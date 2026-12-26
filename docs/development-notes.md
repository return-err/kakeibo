# Development Notes

## Go

### error インターフェース

`Error() string` メソッドさえ実装していれば、その型は `error` として扱えます。独自のエラー型もこれだけで作れます。

```go
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}
```

この例はポインタレシーバなので、`error` になるのは `*ValidationError` のほうです。

### インターフェースの実装チェック

```go
var _ domain.EntryRepository = (*EntryRepository)(nil)
```

「`*EntryRepository` は `domain.EntryRepository` をちゃんと実装してる？」をコンパイル時に確認する定番の書き方です。インスタンスは作らないし、あとからインターフェースにメソッドが増えても、実装漏れはコンパイルエラーで気づけます。

### defer と t.Cleanup、どっちが先？

先に動くのは `defer` です。

- `defer`：その関数を抜けるときに実行
- `t.Cleanup()`：テストとサブテストが全部終わってから実行（複数ある場合は、後に登録したものから順番に）

なので `defer db.Close()` と書くと、`t.Cleanup()` が動く頃には DB が閉じています。クローズも `t.Cleanup()` にして、最初に登録しておけば安心です。

```go
db := setupTestDB(t)

// 最初に登録 → 最後に実行される
t.Cleanup(func() {
	db.Close()
})

// 後に登録 → 先に実行されるので、まだ DB が使える
t.Cleanup(func() {
	cleanupTestData(t, db)
})
```

## Environment

### godotenv.Load() がうまく動かないとき

`godotenv.Load()` は、引数なしだとカレントディレクトリの `.env` を読みます。動かないときは、このあたりを確認してみましょう。

- `.env` の場所が思っていたところと違う
- Dockerfile の `WORKDIR` と `.env` の場所がずれている
- `.dockerignore` で除外されていて、イメージにコピーされていない

Docker Compose なら、`env_file` で環境変数を渡すのがおすすめです。

```yaml
services:
  app:
    env_file:
      - .env
```

これなら `.env` をイメージに入れなくて済みます。`.env` がなくてもアプリが落ちないようにしておきましょう。本番でも、環境変数は実行環境から渡すのが安心です。

## PostgreSQL

### UUID 型を Go で受け取るとき

NULL じゃなければ、そのまま `string` に Scan できます。ただ、NULL を `string` に Scan するとエラーになるので、次のどれかで対応します。

#### 方法 1：sql.NullString を使う

```go
var parentID sql.NullString

if err := row.Scan(&parentID); err != nil {
	return err
}

if parentID.Valid {
	// parentID.String を使う
}
```

NULL かどうかが `Valid` でひと目でわかります。

#### 方法 2：*string を使う

```go
var parentID *string

if err := row.Scan(&parentID); err != nil {
	return err
}

if parentID != nil {
	// *parentID を使う
}
```

NULL なら `nil` になります。シンプルに書きたいときや、そのまま JSON で `null` を返したいときに便利です。

#### 方法 3：SQL 側で COALESCE を使う

```sql
SELECT COALESCE(parent_id::text, '')
FROM accounts;
```

NULL が空文字になるので、普通の `string` で受け取れます。NULL と空文字を区別したい場合には向きません。

> 💡 必要に応じて、UUID 専用の型やライブラリを使うのもアリです。