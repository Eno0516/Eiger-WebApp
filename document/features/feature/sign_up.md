# 初期登録機能 設計ドキュメント

## 概要

LINE Login 後の初回ユーザー向けに、**アプリ内の入力欄**で初期登録を行うページ。
本名・学籍番号などの個人情報は、**バックエンドを通さず、フロントから GAS（Google Apps Script）の Web アプリへ直接送り**、Google スプレッドシート（Global Sheet）にのみ保存する。
app DB には、個人情報を持たない（`display_name` と `is_registered` のみ）。

> 方針変更（以前の設計との違い）
> - 以前: 外部 LIFF フォームを新規タブで開き、`window.focus` で完了を検知していた
> - 今回: アプリ内の入力欄から GAS へ直接送る。外部フォーム・タブ遷移・`VITE_LIFF_SIGNUP_FORM_URL` は不要

---

## 登録状態の管理

`users` テーブルの `is_registered` カラムで、初期登録の完了を管理する。
`circle_members` のロール（visitor / member / admin）は、サークル内の役割の管理に専念させる。

```sql
ALTER TABLE users ADD COLUMN is_registered BOOLEAN NOT NULL DEFAULT false;
```

| 状態 | users.is_registered | circle_members.role |
|------|---------------------|---------------------|
| LINE ログインのみ | false | レコードなし |
| 初期登録完了 | true | レコードなし（サークル未申請） |
| サークル申請中 | true | visitor |
| 承認済みメンバー | true | member / admin |

---

## 個人情報の保存方針

個人情報は **Google スプレッドシートにのみ保存** し、app DB には書き込まない。
バックエンド（Go）は、本名・学籍番号に **一切触れない**。

### 収集する情報

| 項目 | 保存先 | 送信先 |
|------|--------|--------|
| 本名 | Global Sheet のみ | GAS |
| 学籍番号 | Global Sheet のみ | GAS |
| 部内あだ名（display_name） | app DB（users テーブル） | バックエンド |

大学・学部・学科・学年の保存先は **未決事項**（後述）。

### キー

Global Sheet の行は **`line_user_id`**（LINE の `sub`）をキーとする。
値は、フロントから送らせず、**GAS が LINE の ID トークンを検証して取り出す**（次の「本人確認」を参照）。

### Sheets データのアクセス権限

| アクセス者 | 閲覧範囲 |
|-----------|---------|
| `system_admin` | 全ユーザーの初期登録データ |
| サークル `admin` | 自分のサークルの `circle_members` に存在するユーザーのみ |
| それ以外 | 閲覧不可 |

サークル admin が閲覧する際、バックエンドは `circle_members` を参照してフィルタリングを行う（pass-through 表示。app DB には保存しない）。

---

## 本人確認（なりすまし対策）

GAS の Web アプリは、URL を知っていれば誰でも呼べる。他人の ID を勝手に書き込ませないため、**LINE の ID トークン**で本人確認する。

| 項目 | 内容 |
|------|------|
| フロントが送るもの | 入力内容 + LINE の ID トークン（`liff.getIDToken()`） |
| フロントが送らないもの | `line_user_id`・JWT（送らせない） |
| GAS の検証 | LINE の検証 API（`https://api.line.me/oauth2/v2.1/verify`）に ID トークンと `client_id`（チャネル ID）を渡す |
| 検証後 | レスポンスの `sub` を `line_user_id` として使う |
| 検証に失敗 | 書き込まず、エラーを返す |

- フロントの JavaScript に埋め込んだ合言葉は、誰でも見られるため、**本人確認には使わない**。
- ID トークンは有効期限が短い（約 1 時間）。期限切れのときは、再ログインを促す。

---

## 活動フォームとの自動紐付け

ユーザーが活動フォームに回答するとき、**毎回、名前・学籍番号を入力させない**ことを原則とする。
LIFF SDK が自動で `line_user_id` を付与するため、バックエンドが集計時に初期登録シートと JOIN して、名前などを補完する。

```
[初期登録 Sheets（Global Sheet）]
line_user_id | 本名 | 学籍番号 | created_at

[活動フォーム Sheets]（LIFF 経由で line_user_id を自動付与）
line_user_id | 回答内容 | タイムスタンプ

↓ バックエンドが集計 API 呼び出し時に JOIN

[admin への集計結果]
本名 | 学籍番号 | 回答内容
```

### 制約

- 活動フォームの LIFF は `line_user_id` を自動送信する設計であること
- JOIN は集計 API のレスポンス生成時のみ行い、結果は app DB に保存しない（pass-through）

---

## ページ仕様

### `/sign_up`（初期登録ページ）

| 項目 | 内容 |
|------|------|
| 認証要否 | LINE 認証済みであること（未認証 → LINE ログイン画面へ） |
| 個人情報登録 | 不要（is_registered = false でもアクセス可能） |
| クエリパラメータ | `redirect_url`（登録完了後の遷移先。省略時は `/`） |
| 登録完了済みでのアクセス | `/` にリダイレクト |

#### 表示内容

- 入力欄: 本名・学籍番号・あだ名（display_name）
- **個人情報の利用目的の説明**（例:「サークルの名簿作成・連絡のために使います」）
- 送信ボタン（送信中は無効化）
- 失敗時のエラー表示と、再送信

### `/`（ホーム）

| 項目 | 内容 |
|------|------|
| 認証要否 | LINE 認証済みであること（未認証 → LINE ログイン画面へ） |
| 個人情報登録 | 不要（is_registered = false でも閲覧可能） |

---

## ユーザーフロー

### 初期登録フロー

```plantuml
@startuml
actor User
participant "フロント\n(/sign_up)" as FE
participant "GAS Web アプリ" as GAS
participant "LINE 検証 API" as LINE
database "Global Sheet" as Sheet
participant "バックエンド" as BE
database "app DB" as DB

User -> FE : 本名・学籍番号・あだ名を入力して送信
FE -> FE : liff.getIDToken()
FE -> GAS : POST {id_token, real_name, student_id}
GAS -> LINE : verify(id_token, client_id)
LINE --> GAS : sub (= line_user_id)
GAS -> Sheet : line_user_id をキーに upsert
GAS --> FE : {status: ok}
FE -> BE : POST /auth/signup {display_name} + JWT
BE -> DB : display_name 更新, is_registered = true
BE --> FE : 200
FE -> User : redirect_url（省略時は /）へ遷移
@enduml
```

### 順序と失敗時の扱い

1. **GAS（シート書き込み）→ バックエンド（is_registered 更新）の順**で呼ぶ。
   - シートに書けていないのに、`is_registered = true` になることを防ぐ。
2. GAS の書き込みは **upsert**（同じ `line_user_id` の行があれば更新）にする。
   - バックエンドが失敗して再送信しても、行が重複しない。
3. GAS が失敗 → バックエンドは呼ばず、エラーを表示して再送信を促す。
4. バックエンドが失敗 → エラーを表示して再送信を促す（GAS 側は upsert なので、再送信しても安全）。

### 活動フォーム集計フロー

```
1. ユーザーが LIFF 活動フォームを回答（line_user_id が自動付与）
2. 活動フォーム Sheets に line_user_id + 回答内容が記録される
3. circle admin が集計 API を呼び出す
4. バックエンドが:
   a. 活動フォーム Sheets から回答行を取得
   b. 各行の line_user_id で初期登録 Sheets を参照（JOIN）
   c. 本名・学籍番号を補完してレスポンスを返す（app DB には保存しない）
```

### ホーム（`/`）アクセスフロー

```
1. ユーザーが `/` にアクセス
2. 認証状態を確認
   - 未認証 → LINE 認証ページへリダイレクト
   - 認証済み（is_registered = false でも可） → ホームコンテンツを表示
```

---

## ルーティング一覧

| パス | 認証 | is_registered | 説明 |
|------|------|--------------|------|
| `/` | 必須（LINE 認証） | 不要 | ホーム。未認証は LINE ログインへリダイレクト |
| `/sign_up` | 必須（LINE 認証） | 不要 | 初期登録ページ。完了済みなら `/` へリダイレクト |

---

## API エンドポイント

| Method | Path | 必要ロール | 説明 |
|--------|------|-----------|------|
| GET | `/users/me` | ログイン済み | 自分のユーザー情報取得（is_registered 確認に使用） |
| POST | `/auth/signup` | ログイン済み | あだ名の登録・`is_registered` 更新（**個人情報は受け取らない**） |
| GET | `/circles/:id/members/:userId/signup-form-response` | admin（対象サークル）または system_admin | 対象ユーザーの初期登録 Sheets 回答を取得（pass-through） |
| GET | `/circles/:id/activities/:activityId/responses` | admin（対象サークル） | 活動フォーム回答一覧（初期登録 Sheets と JOIN して名前等を補完） |

GAS の Web アプリ（フロントから直接呼ぶ）は [global_sheet.md](../../gas/global_sheet.md) を参照。

---

## 環境変数

```
VITE_GAS_GLOBAL_SHEET_URL=   # GAS Web アプリ（初期登録データ書き込み）の URL
VITE_LIFF_ID=                # LIFF アプリの ID
```

`VITE_LIFF_SIGNUP_FORM_URL` は使わない（削除する）。

---

## 未決事項

- **大学・学部・学科・学年の保存先**
  - 案 A: Global Sheet のみ（個人情報として扱う。`sign_up.md` の旧案）
  - 案 B: app DB の `user_profiles`（個人を特定しない属性として扱う。`gas/overview.md` の旧案）
  - 現在のコードの `user_profiles` テーブルとの整合を確認して決める
- 学籍番号を本当に集めるか（必要なら残す。不要なら、項目ごと削除する）
- `redirect_url` のホワイトリスト検証（オープンリダイレクト対策）
- GAS 側の連続送信の制限（`LockService`、回数制限）
- Circle Sheet へのコピー（[circle_sheet.md](../../gas/circle_sheet.md)）のキーを、`app_uuid` から `line_user_id` へ変更するか

---

## 実装タスク（骨格）

### GAS

- [ ] `doPost`: ID トークンを LINE の検証 API で確認し、`sub` を取得
- [ ] Global Sheet へ `line_user_id` をキーに upsert
- [ ] 本名・学籍番号をログに出さない

### Backend

- [ ] `users` テーブルに `is_registered` カラム追加（マイグレーション）
- [ ] `POST /auth/signup` エンドポイント（`display_name` 更新・`is_registered = true`）
- [ ] `User` エンティティに `IsRegistered` フィールド追加
- [ ] `GET /circles/:id/members/:userId/signup-form-response` 骨格（pass-through）
- [ ] `GET /circles/:id/activities/:activityId/responses` 骨格（Sheets JOIN、app DB に保存しない）

### Frontend（user アプリ）

- [ ] `SignUpPage`（`/sign_up`）: 入力欄・送信・エラー表示
- [ ] `features/signup/hooks/`: GAS 呼び出し → `POST /auth/signup` の順に実行する hook
- [ ] 登録完了済みでアクセスした場合は `/` へリダイレクト
- [ ] `RequireAuth` ガードを `/` にも適用
- [ ] `LiffFormLink` と `VITE_LIFF_SIGNUP_FORM_URL` の削除（不要になるため）
- [ ] `.env.example` に `VITE_GAS_GLOBAL_SHEET_URL` を追加
