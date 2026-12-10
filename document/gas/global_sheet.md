# Global Sheet — 初期登録データ書き込み

## 概要

初期登録時に本名・学籍番号を Global Sheet に書き込む GAS web app。
フロントエンドから直接呼ばれ、**LINE の ID トークンを検証して、本人の `line_user_id` を取り出す**。
閲覧権限は system_admin のみ（Google Sheets の共有設定で管理）。

## スプレッドシートスキーマ

| 列 | カラム名 | 型 | 説明 |
|---|---|---|---|
| A | line_user_id | string | LINE の `sub`（ID トークンの検証結果。他シートとの JOIN キー） |
| B | real_name | string | 本名 |
| C | student_id | string | 学籍番号 |
| D | created_at | datetime | 初回の書き込み日時（GAS が自動付与） |
| E | updated_at | datetime | 最終更新日時（GAS が自動付与） |

## GAS web app エンドポイント

### POST（doPost）

フロントエンドから `fetch` で呼び出す。

**リクエスト（JSON body）**

```json
{
  "id_token": "<liff.getIDToken() の値>",
  "real_name": "山田太郎",
  "student_id": "2023001"
}
```

- `line_user_id` や JWT は、リクエストに **含めない**（GAS が ID トークンから取り出す）。

**レスポンス（成功）**

```json
{ "status": "ok" }
```

**レスポンス（失敗）**

```json
{ "status": "error", "message": "..." }
```

## 処理の流れ

1. `id_token` を LINE の検証 API（`https://api.line.me/oauth2/v2.1/verify`）に渡す（`client_id` はチャネル ID）
2. 検証に失敗（不正・期限切れ）→ 書き込まずに `status: error` を返す
3. 検証結果の `sub` を `line_user_id` とする
4. `line_user_id` で既存の行を探す
   - あれば `real_name` / `student_id` / `updated_at` を更新（**upsert**）
   - なければ新しい行を追加
5. `status: ok` を返す

upsert にする理由: バックエンドの登録に失敗してユーザーが再送信しても、行が重複しないため。

## 認証・セキュリティ

- GAS web app は「自分のアカウントで実行」「全員がアクセス可能」で公開する
- **本人確認は LINE の ID トークンの検証で行う**。フロントに埋め込んだ合言葉は、誰でも見られるため、使わない
- ID トークンの有効期限は短い（約 1 時間）。期限切れは、エラーとして返し、フロントが再ログインを促す
- 本名・学籍番号はログに出力しない（GAS 側でも同様）
- スプレッドシート自体の閲覧権限を system_admin に限定する
- 連続送信の対策として、`LockService` による排他制御と、回数制限を検討する（未決）

## フロントエンド実装メモ

- `VITE_GAS_GLOBAL_SHEET_URL` 環境変数に GAS web app の URL を設定する
- 呼び出しの順序: **GAS（このエンドポイント）→ バックエンド（`POST /auth/signup`）**
  - シートに書けていないのに `is_registered = true` になることを防ぐ
- GAS が失敗した場合は、バックエンドを呼ばず、再送信を促す
- バックエンドが失敗した場合も、再送信を促す（GAS は upsert なので安全）
- 詳細なフローは [sign_up.md](../features/feature/sign_up.md) を参照
