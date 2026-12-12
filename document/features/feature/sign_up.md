# 初期登録機能 設計ドキュメント

## 概要

LINE Login 後の初回ユーザー向けに、**アプリ DB に置いてよい範囲の情報だけ**を入力させる初期登録ページ。
本名・学籍番号などの個人情報は、**初期登録では集めない**。サークルへ参加申請するときに初めて入力させ、GAS 経由でそのサークル専用のスプレッドシート（Circle Sheet）にだけ保存する（[circle_sheet.md](../../gas/circle_sheet.md)）。

> 方針変更の履歴
> - 当初: 外部 LIFF フォーム → 次: アプリ内入力 + GAS（Global Sheet に本名・学籍番号）
> - 現在: 初期登録は DB の項目のみ。個人情報は、サークル申請時に Circle Sheet へ（Global Sheet は廃止）

---

## 登録状態の管理

`users` テーブルの `is_registered` カラムで、初期登録の完了を管理する。
API が返す `is_registered`（`GET /users/{id}`）は、このフラグに加えて **プロフィールの必須項目（あだ名・大学・学部・学年）が規則どおり揃っているか** まで見た値。規則を後から厳しくした場合などで項目が欠けたユーザーは `false` になり、`/sign_up` で補う（DB のフラグ自体は変えない）。
`circle_members` のロール（visitor / member / admin）は、サークル内の役割・承認状態の管理に専念させる（**承認済みメンバーかどうかの正は app DB**）。

| 状態 | users.is_registered | circle_members.role |
|------|---------------------|---------------------|
| LINE ログインのみ | false | レコードなし |
| 初期登録完了 | true | レコードなし（サークル未申請） |
| サークル申請中 | true | visitor |
| 承認済みメンバー | true | member / admin |

---

## 収集する情報

| 項目 | 保存先 | いつ | 送信先 |
|------|--------|------|--------|
| 部内あだ名（display_name） | app DB | 初期登録 | バックエンド |
| 大学・学部・学年 | app DB | 初期登録 | バックエンド |
| 本名・学籍番号 | **Circle Sheet のみ** | **サークル申請時** | GAS（バックエンドを通さない） |

### 入力規則（フロント・バックの両方で検証する）

| 項目 | 必須 | 規則 |
|------|------|------|
| あだ名（display_name） | 必須 | ひらがなと長音（ー）のみ、1〜6 文字（`^[ぁ-ゖー]{1,6}$`）。入力欄の下に「本名は入れず、あだ名を入れてください（ひらがな6文字以内）」と表示する。あだ名の変更 API（`PATCH /users/{id}/display-name`）にも同じ規則を適用する |
| 大学 | 必須 | 空・空白のみは不可 |
| 学部 | 必須 | 空・空白のみは不可 |
| 学年（grade） | 必須 | 選択式: B1〜B4（学部）・M1・M2（修士）・D（博士）・OB・OG（卒業生） |

バックエンド（Go）は、本名・学籍番号に一切触れない。個人情報のシートは、アプリ・GAS からは読み出さない（管理者が Google ログインの権限で閲覧する）。

---

## ページ仕様

### `/sign_up`（初期登録ページ）

| 項目 | 内容 |
|------|------|
| 認証要否 | LINE 認証済みであること（未認証 → LINE ログイン画面へ） |
| クエリパラメータ | `redirect_url`（登録完了後の遷移先。省略時は `/`。アプリ内パスのみ許可） |
| 登録完了済みでのアクセス | `redirect_url`（省略時 `/`）へリダイレクト（完了 = 登録フラグが true で、必須項目も揃っている） |
| 登録済みだが必須項目が欠けている場合 | 登録フォームを表示し、入力し直して補完できる |

表示内容: あだ名・大学・学部・学年の入力欄、送信ボタン（送信中は無効化）、失敗時のエラー表示と再送信。

### `/`（ホーム）

LINE 認証済みで、初期登録が完了していること。未完了（未登録・必須項目の欠落）の場合は、`/sign_up?redirect_url=<元のパス>` へリダイレクトする。入力が終わると元のパスへ戻る。

---

## ユーザーフロー

### 初期登録

```plantuml
@startuml
actor User
participant "フロント\n(/sign_up)" as FE
participant "バックエンド" as BE
database "app DB" as DB

User -> FE : あだ名・大学・学部・学年を入力して送信
FE -> BE : POST /auth/signup + JWT
BE -> DB : プロフィール保存, is_registered = true
BE --> FE : 201
FE -> User : redirect_url（省略時は /）へ遷移
@enduml
```

### サークル申請（個人情報の書き込み）

```plantuml
@startuml
actor User
participant "フロント" as FE
participant "GAS Web アプリ" as GAS
participant "LINE 検証 API" as LINE
database "Circle Sheet" as Sheet
participant "バックエンド" as BE
database "app DB" as DB

User -> FE : 本名・学籍番号を入力して申請
FE -> FE : liff.getIDToken()
FE -> GAS : POST {id_token, circle_key, real_name, student_id}
GAS -> LINE : verify(id_token, client_id)
LINE --> GAS : sub (= line_user_id)
GAS -> Sheet : line_user_id をキーに upsert
GAS --> FE : {status: ok}
FE -> BE : POST /circles/{id}/apply + JWT
BE -> DB : circle_members に visitor を作成
BE --> FE : 201
@enduml
```

順序と失敗時の扱い:

1. **GAS（シート書き込み）→ バックエンド（申請作成）の順**で呼ぶ
2. GAS の書き込みは upsert（再送信しても行が重複しない）
3. GAS が失敗 → バックエンドは呼ばず、エラー表示と再送信を促す
4. バックエンドが失敗 → エラー表示と再送信を促す

### 本人確認（なりすまし対策）

GAS の Web アプリは URL を知っていれば誰でも呼べる。**LINE の ID トークン**を、GAS 自身が LINE に問い合わせて検証する（アプリの検証結果は信用しない）。詳細は [circle_sheet.md](../../gas/circle_sheet.md)。

---

## ルーティング一覧

| パス | 認証 | is_registered | 説明 |
|------|------|--------------|------|
| `/` ほか、`/sign_up` 以外の認証必須ページ | 必須（LINE 認証） | **必要**（未完了は `/sign_up` へ） | ホーム・サークル・イベントなど |
| `/sign_up` | 必須（LINE 認証） | 不要 | 初期登録ページ。完了済みなら遷移先へリダイレクト |

## API エンドポイント

| Method | Path | 必要ロール | 説明 |
|--------|------|-----------|------|
| GET | `/users/{id}` | ログイン済み | ユーザー情報取得（is_registered 確認に使用）。登録状況を問わず呼べる |
| POST | `/auth/signup` | ログイン済み | あだ名・大学・学部・学年の登録、`is_registered` 更新（**個人情報は受け取らない**）。登録済みでも必須項目が欠けていれば、更新して補完できる（完全に登録済みなら 409） |
| POST | `/circles/{id}/apply` | ログイン済み・登録済み | サークル参加申請（visitor 作成）。呼ぶ前に、フロントが GAS を呼ぶ |

### 登録の強制（バックエンド）

フロントのガードだけでは API を直接叩いて回避できるため、バックエンドでも強制する。
`RequireRegistered` ミドルウェア（`JWTAuth` の後段）が、登録が完了していないユーザーに **403** を返す。

| 対象 | 登録の完了 |
|------|-----------|
| `POST /auth/line`（認証前）、`POST /auth/logout`、`POST /auth/signup`、`GET /users/{id}` | 不要 |
| 上記以外のログイン済み API（サークル一覧・参加申請・イベント・ユーザー一覧・あだ名変更・ミニアプリ） | 必要 |
| system_admin / circle_admin 専用の API | ロールで制御（登録の完了は問わない） |

アプリ・GAS が個人情報のシートを読む API（旧: signup-form-response、活動フォーム回答との JOIN）は作らない。

## 環境変数

```
VITE_LIFF_ID=                  # LIFF アプリの ID
VITE_GAS_CIRCLE_SHEET_URL=     # GAS Web アプリ（サークル申請時の書き込み）の URL
```

---

## 決定事項

- 大学・学部・学年は **app DB** に保存する
- 本名・学籍番号は **サークル申請時** に集め、サークルごとの Circle Sheet にだけ置く（Global Sheet は無い）
- 承認済みメンバーかどうかは **app DB** が持つ（シートは申請者の自己申告）
- サークル admin は、自分の Google 権限で Circle Sheet を読み（ブラウザから Sheets API）、バックエンドから取得したメンバー情報と `line_user_id` で突き合わせた画面を見る。突き合わせはブラウザ内で行い、本名・学籍番号はバックエンドに送らない
- 登録済みユーザーが `/sign_up` を開いたら、`redirect_url` へ戻す
- `redirect_url` は、アプリ内パス以外を `/` にする（`resolveRedirectUrl`）

## 未決事項

- 学籍番号を本当に集めるか（不要なら項目ごと削除）
- GAS 側の連続送信の回数制限（`LockService` は導入する。回数制限は未導入）
- サークルごとに本名・学籍番号を入力し直す手間の扱い
- admin 画面の Google ログイン（OAuth クライアント ID の用意、同意画面の運用）

---

## 実装タスク

### GAS（[circle_sheet.md](../../gas/circle_sheet.md)）

- [ ] `gas/circle_sheet/Code.gs`: ID トークン検証 → `circle_key` で対応表からシートを決定 → upsert
- [ ] デプロイ・スクリプトプロパティ設定（`LINE_CHANNEL_ID`、`CIRCLE_SHEETS`）
- [x] 旧 `gas/global_sheet/` の削除

### Backend

- [x] `users.is_registered`・`POST /auth/signup`
- [x] `RequireRegistered` ミドルウェア（未完了は 403）、`is_registered` を必須項目の充足まで見た値にする
- [ ] サークル admin 向けに、申請者・メンバー（あだ名・属性・承認状態・`line_user_id`）を返す

### Frontend（user アプリ）

- [x] `LiffFormLink` と `VITE_LIFF_SIGNUP_FORM_URL` の削除
- [x] 登録済みなら `redirect_url` へ戻す
- [ ] `useSignUp`・`SignUpForm` を、DB の項目のみ・バックエンドのみ呼ぶ形に戻す（本名・学籍番号を外す）
- [ ] サークル申請の hook（GAS → `POST /circles/{id}/apply`）と入力欄
- [ ] `.env.example` を `VITE_GAS_CIRCLE_SHEET_URL` に変更
- [x] 登録ガード（`RequireRegistered`）を、`/sign_up` 以外の認証必須ページに適用

### Frontend（admin アプリ）

- [ ] Google ログイン（`spreadsheets.readonly`）→ Circle Sheet を読む hook
- [ ] シートの行とバックエンドのメンバー情報を `line_user_id` で突き合わせた一覧画面
