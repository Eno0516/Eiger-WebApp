# LINE連携機能 設計ドキュメント

## 概要

LINE Login（LIFF）をアプリの認証基盤として使用し、かつ公式LINE（Messaging API）でメッセージ送信を行う機能。

---

## 使用するLINEサービス

| サービス | 用途 |
|---|---|
| LINE Login | アプリへのログイン認証（OAuth 2.0 + OpenID Connect） |
| LIFF（LINE Front-end Framework） | LINE Login の実行・userId取得・LIFFフォーム |
| LINE Messaging API | BotからユーザーへのDM送信 |

すべて無料枠で利用可能。Messaging APIは月1000通まで無料。

---

## ログイン認証の仕組み（LIFF方式）

```
① ユーザーが「LINEでログイン」ボタンをクリック
        ↓
② LIFF SDK が LINE Login 画面を起動
        ↓
③ 認証成功後、LIFF SDK が IDトークンを取得
        ↓
④ フロントが IDトークン をバックエンドに送信（userId を直接送らない）
        ↓
⑤ バックエンドが LINE の公開鍵で署名を検証し、line_user_id を取得
        ↓
⑥ JWT を発行して返却
```

**セキュリティ原則**: userId をフロントからそのまま送るのではなく、LINE が署名した IDトークンをバックエンドで検証する。

## Messaging API 連携（メッセージ送信）

```
① メンバーが公式LINEを友だち追加（事前に必要）
        ↓
② ログイン時に取得した line_user_id を app DB に保存済み
        ↓
③ Admin が送信操作 or 自動トリガー
        ↓
④ バックエンドが app DB の line_user_id を使って push 送信
```

---

## 前提条件

- BotからのDMは、**ユーザーが先に公式LINEを友だち追加している場合のみ送信可能**
- 友だち追加が未完了のユーザーにはDMを送れない
- サークル参加申請は、`liff.getFriendship()` で友だち未追加と判定されたら送信せず、友だち追加を案内する（他の機能は未追加でも利用可）
- LINE連携は任意か必須かを要検討（フリマ機能・送迎機能で招待リンクが必要なため、実質必須になりうる）

---

## ユーザーフロー

### LINE連携フロー
```
1. メンバーがアプリ内「LINEと連携する」ボタンをクリック
2. LIFFページが起動
3. liff.init() → liff.getProfile() で userId を取得
4. userId を API に POST
5. バックエンドが users テーブルの line_user_id を更新
6. 連携完了表示
```

### 招待リンク送信フロー（Adminが実行）
```
1. Admin が対象メンバーに招待リンクを送信
2. バックエンドが対象ユーザーの line_user_id を取得
3. LINE Messaging API の pushMessage で個人チャットに送信
4. 送信完了
```

---

## API エンドポイント

| Method | Path | 必要ロール | 説明 |
|--------|------|-----------|------|
| POST | `/line/connect` | member以上 | LIFFから取得したuserIdを紐付け |
| DELETE | `/line/connect` | member以上 | LINE連携を解除 |
| POST | `/line/send/:userId` | admin | 指定ユーザーに招待リンクを送信 |
| POST | `/line/webhook` | 不要（LINE署名検証） | LINEからのWebhookを受信 |

---

## DBスキーマ変更

`users` テーブルに以下カラムを追加。

```sql
-- xxx_add_line_user_id.sql

-- +migrate Up
ALTER TABLE users
  ADD COLUMN line_user_id VARCHAR(255);

-- +migrate Down
ALTER TABLE users
  DROP COLUMN IF EXISTS line_user_id;
```

`line_user_id` は NULL 許容（未連携の場合はNULL）。

---

## フロントエンド実装

```typescript
// LIFF初期化・userId取得
await liff.init({ liffId: process.env.LIFF_ID })

if (!liff.isLoggedIn()) {
  liff.login()
  return
}

const profile = await liff.getProfile()
// profile.userId をバックエンドに送る
await api.post('/line/connect', { lineUserId: profile.userId })
```

LIFFのSDKは `@line/liff` パッケージで導入。

---

## サークルと LINE グループの連携（グループへの告知用）

イベントの告知を、公式 LINE からサークルの LINE グループへ送るために、サークルとグループを紐づける。

### 前提
- 公式 LINE をサークルの LINE グループに招待しておく（運用）
- 連携できるのは、そのサークルの **admin** だけ（システム管理者でも、admin でないサークルには連携できない）

### 連携の手順
```
1. 公式 LINE が入っているグループの中で、admin が「連携」と送る
   （admin のサークルが複数あるときは「連携 サークル名」）
2. Webhook が message イベントを受け取り、送った人の LINE ID から admin のサークルを特定する
3. サークルとグループ ID を保存し、グループに結果を返信する
```

- 個人トークや、「連携」で始まるだけの普通の会話には反応しない
- すでに別のサークルに連携済みのグループには連携できない（409 相当・返信で伝える）
- サークルのグループを変えたいときは、新しいグループで「連携」し直す（置き換わる）
- グループ ID は LINE が署名つき Webhook で教えてくれる値のため、利用者に入力させない

### DB
```sql
-- 000010_create_circle_line_groups.up.sql
CREATE TABLE circle_line_groups (
    circle_id UUID PRIMARY KEY REFERENCES circles (id) ON DELETE CASCADE,
    group_id  TEXT NOT NULL UNIQUE,
    linked_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
```
`circles` の sqlc 生成コードに手を入れないよう、別の表にしている。


## LINE グループへの告知の予約（イベントミニアプリ）

イベントの告知（タイトル・日付・イベントページの URL）を、指定した日時にサークルの LINE グループへ送る予約。
予約の登録・変更・取り消しと管理画面（#97）、送信するスケジューラ（#98）。

### 規則
- 登録・変更・取り消し・一覧は、そのサークルの **admin だけ**
- 状態は `scheduled`（送信待ち）/ `sent`（送信済み）/ `cancelled`（取り消し済み）/ `failed`（送信失敗）
- 過去（現在を含む）の日時は、登録も変更もできない（400 `PAST_SCHEDULE`）
- サークルの LINE グループが未連携だと登録できない（409 `GROUP_NOT_LINKED`）。管理画面にも、連携が必要な旨を出す
- 送信済み・取り消し済みの予約は、変更も取り消しもできない（409 `NOT_SCHEDULED`）。状態の確認と更新は DB で 1 文にまとめ、送信と同時に操作されても取りこぼさない
- 取り消しても記録は残る（取り消し済みとして一覧に出る）
- 同じイベントに、複数の予約を登録できる
- 文面は予約には持たず、送信時にそのときのイベントの内容から作る（タイトルを直した場合も、最新の内容で送れる）
- 確定済みのイベントでも、告知は予約できる

### API（`/api/v1/miniapps/event`）
| メソッド | パス | 内容 |
|---|---|---|
| GET | `/events/{eventID}/announcements` | 予約の一覧と、LINE グループの連携状況（`groupLinked`） |
| POST | `/events/{eventID}/announcements` | 予約を登録 `{scheduledAt}`（RFC 3339） → 201 |
| PUT | `/announcements/{announcementID}` | 日時を変える `{scheduledAt}` → 204 |
| POST | `/announcements/{announcementID}/cancellation` | 取り消す → 204 |

### DB
`event_announcements`（ミニアプリのマイグレーション 004）。`id` / `event_id` / `scheduled_at` / `status` / `sent_at` / `created_at` / `updated_at`。
本体の `circle_line_groups`（上の節）は、本体が `FindGroupID` で引き、ミニアプリには「連携済みか」だけを渡す（`Deps.LineGroups`）。


### 送信（スケジューラ）
予約の時刻になった告知を、サーバーのプロセス内で 30 秒ごとに確認して、サークルの LINE グループへ push する（サービスは分けない）。

- 文面: `【タイトル】` / `開催日: 2026年12月20日` / `詳細・参加の申込はこちら` / `<APP_BASE_URL>/events/<イベントID>`。送信時のイベントの内容から作る
- **二重送信を防ぐ**: 送る前に、その予約を DB 上で確保する（`FOR UPDATE SKIP LOCKED` で 1 文）。同時に動く実行・複数のインスタンスのうち、確保できた 1 つだけが送る。再起動をまたいでも、送信済みの予約は確保されない
- **失敗**: 理由（`last_error`）と回数（`attempts`）を記録し、5 分後に再試行する。最大 3 回（最初を含む）失敗したら `failed`（送信失敗）にして、それ以上は送らない。`failed` は管理画面に「送信失敗」と出る
- 確保した実行が送信の途中で落ちた場合は、5 分後に別の実行が引き継ぐ（この場合は、まれに二重に届く可能性がある。確保から送信までの間に落ちた場合のみ）
- 日時を変えると、回数と失敗の理由はリセットされ、新しい日時から送る
- 動く条件: DB がある / LINE の送信手段（`LINE_MESSAGING_*`）がある / `APP_BASE_URL` がある。揃っていなければ、送らない（起動時に警告をログに出す）

### 環境変数
```
APP_BASE_URL=https://app.example.com   # フロントエンドの公開 URL（告知のリンクに使う）
```

## 環境変数

```
LINE_MESSAGING_CHANNEL_SECRET=        # Messaging API チャネルシークレット（Webhook署名検証に使用）
LINE_MESSAGING_CHANNEL_ACCESS_TOKEN=  # Messaging API 長期チャネルアクセストークン（push / reply に使用）
# 2つとも設定されたときだけ、通知と Webhook が有効になる（未設定なら何も送らない）
LIFF_ID=                   # LIFFアプリのID
```

---

## LINE Developersコンソール設定

| 設定 | 内容 |
|---|---|
| Messaging APIチャネル | Webhookを有効化し、`https://api.agriculture-wo.com/api/v1/line/webhook` を設定し「Webhookの利用」をオン、応答メッセージはオフ。admin が公式アカウントを友だち追加していることが前提 |
| LINE Loginチャネル | LIFFアプリを追加し、エンドポイントURLをフロントのLIFFページに設定 |
| LIFF | Endpoint URLにアプリ内のLINE連携ページのURLを設定 |

---

## セキュリティ要件

| 要件 | 対応方針 |
|---|---|
| Webhook署名検証 | `X-Line-Signature` ヘッダを `LINE_CHANNEL_SECRET` で検証 |
| userId の詐称防止 | LIFFはLINEが署名するため、フロントから送られたuserIdは信頼可能 |

---

## 未決事項

- LINE連携を「任意」「必須」どちらにするか
- 連携していないユーザーへのフォールバック（招待リンクを送れない場合の代替手段）

---

## LIFFフォームによるイベント参加管理

### 背景・Googleフォームでは要件を満たせない理由

Googleフォームでは LINE userId を取得できないため、回答者と LINE アカウントを回答時点で紐付けることが不可能。
結果として「参加確定者だけに LINE で URL を送る」が技術的に成立しない。

→ 回答時点で LINE userId を取得できる **LIFFフォーム** に置き換える。

---

### LIFFフォームのメリット

| 項目 | 内容 |
|---|---|
| userId 自動取得 | 回答時点で LINE userId を取得し、回答内容と 1 行で Spreadsheet に保存 |
| 動的フォーム | アプリ登録済みユーザーには「名前・学部」などの入力項目を非表示にできる |
| 参加確定者への push | userId を持つ参加確定者だけに絞って push 送信が可能 |

---

### スプレッドシートへの保存構成

直接書き込みは APIキー漏洩・個人情報漏洩の危険があるため **絶対NG**。

```
LIFFフォーム
   ↓ HTTPS
自前API（バックエンド）  ← 保持せず中継するだけ
   ↓
Googleスプレッドシート
```

- 通信は HTTPS で暗号化されるため個人情報保護法上も問題なし
- 保存先を Google Sheets に一本化し、権限管理は Google に委譲

---

### 本人性モデル

#### アプリ登録済みユーザー

```
Googleアカウント → アプリUUID → LINE userId
```

- 初回 Google ログインで本人性を確立
- LIFF フォーム回答時は LINE userId で照合するため再ログイン不要
- 入力済みの「名前・学部」などの項目を非表示にできる

#### アプリ未登録ユーザー（イベント参加者のみ）

```
LINE userId のみ
```

- Google ログイン不要
- 必要最小限の情報だけ取得

---

### 参加確定者への LINE 送信フロー

```
1. LIFFフォームで回答（LINE userId + 回答内容を Spreadsheet に保存）
2. Spreadsheet で参加確定フラグを付ける（Admin が手動 or 自動化）
3. 参加確定かつ userId がある行だけを対象に push 送信
4. 公式 LINE の友だちが何千人いても userId リストにだけ送るため問題なし
```

---

### 個人情報保護法との整合性

| 観点 | 対応 |
|---|---|
| 保存先の一本化 | Google Sheets のみ。自前APIは中継のみで保持しない |
| 権限管理 | Google アカウントに委譲 |
| 取得情報の最小化 | アプリ未登録者からは必要最小限のみ取得 |
| 利用目的の明示 | フォーム内に明記することで適法 |

---

## 実装タスク（骨格）

### Backend
- [ ] `xxx_add_line_user_id.sql` マイグレーション作成
- [ ] `users` テーブルの `line_user_id` カラム対応（sqlc query追加）
- [ ] `LINE連携 usecase` 骨格（Connect / Disconnect）
- [ ] `LINE送信 usecase` 骨格（pushMessage）
- [ ] `LineHandler` 追加（`/line/connect`, `/line/send/:userId`）
- [ ] `WebhookHandler` 追加（`/line/webhook`・署名検証込み）
- [ ] LINE Messaging API クライアント（`internal/infrastructure/line/`）
- [ ] 環境変数追加（`.env.example`）

### Frontend（user アプリ）
- [ ] `@line/liff` パッケージ導入
- [ ] LINE連携ページ（LIFF起動・userId取得・API送信）
- [ ] 連携済み/未連携の表示切り替え
