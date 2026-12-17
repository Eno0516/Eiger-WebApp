# miniapps/event/backend

サークルのイベント(作成・参加申込・参加者管理・確定)ミニアプリ(バックエンド)。独立した Go モジュールで、本体からは `event.NewHandler` と `event.Migrate` だけを使う。

- 本体から受け取るもの: `Deps`(`MemberDirectory` / `Identity` / `DB`)。本体の `internal` は import しない(`architecture_test.go` で検査)。
- 表はすべて `event_` の接頭辞。版管理の表は `event_schema_migrations`。
- PostgreSQL を使うテストは、`EVENT_TEST_DATABASE_URL` を渡すと実行される(未設定ならスキップ)。使い方は `miniapps/car/backend/README.md` と同じ。
