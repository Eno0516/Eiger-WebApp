# miniapps/car/backend

サークル共有車の予約ミニアプリ(バックエンド)。独立した Go モジュールで、本体からは `car.NewHandler` と `car.Migrate` だけを使う。

## テスト

```bash
cd miniapps/car/backend
go test ./...          # DB なし。PostgreSQL を使うテストはスキップされる
```

PostgreSQL を使うテスト(repository の契約・マイグレーション・排他制約)は、DB を作れる権限を持つ接続先を環境変数で渡すと実行される。
テストごとに専用の DB を作って、終わったら捨てる。

```bash
# 使い捨ての Postgres を起動する(ポートは他と被らないものを選ぶ)
docker run -d --rm --name eiger-car-test-pg -e POSTGRES_PASSWORD=test -p 127.0.0.1:55432:5432 postgres:16-alpine

export CAR_TEST_DATABASE_URL="postgres://postgres:test@127.0.0.1:55432/postgres?sslmode=disable"
go test -race ./...

docker stop eiger-car-test-pg   # --rm なので、止めると消える
```

## DB

- 表はすべて `car_` の接頭辞。版管理の表は `car_schema_migrations` で、本体のマイグレーションとは独立している。
- マイグレーションは `migrations/*.sql` をファイル名の順に適用する(`car.Migrate`。何度呼んでも安全で、同時起動しても 1 回だけ適用される)。
- 重複予約は、usecase の事前チェックに加えて、DB の排他制約(`car_reservations_no_overlap`)で必ず防ぐ。
  この制約には `btree_gist` 拡張が必要(`CREATE EXTENSION` はマイグレーションに含まれる。Neon は対応している)。

## Neon で使うときの注意

- 接続文字列は、**pooled(PgBouncer 経由)ではなく、direct の接続**を使うのが無難。pooled は prepared statement まわりで pgx と相性の問題が出ることがある。
- 無料枠は、5 分アイドルでコンピュートが停止し、次の接続で数百ミリ秒かけて再開する。データは消えない。
