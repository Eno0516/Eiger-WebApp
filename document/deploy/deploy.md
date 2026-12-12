# デプロイ構成

## 構成概要

| 役割 | サービス | 料金 |
|---|---|---|
| フロントエンド（user / admin） | Cloudflare Pages | 完全無料・商用利用 OK |
| バックエンド（Go サーバー） | Railway | 実質無料（後述） |
| データベース（PostgreSQL） | Neon | 無料枠あり |

---

## Cloudflare Pages（フロントエンド）

### 採用理由

- 完全無料・商用利用 OK（Vercel の無料枠は商用 NG）
- 転送量無制限
- GitHub 連携で `main` へのマージで自動デプロイ
- 追加設定ファイル不要

### プロジェクト構成

user と admin はそれぞれ **別の Cloudflare Pages プロジェクト** として作成する。

| プロジェクト | ビルドコマンド | 出力ディレクトリ |
|---|---|---|
| eiger-user | `npm ci && npm run build:user` | `apps/user/dist` |
| eiger-admin | `npm ci && npm run build:admin` | `apps/admin/dist` |

### 初期設定手順

**1. Cloudflare アカウント作成**

https://dash.cloudflare.com/sign-up にアクセスしてアカウントを作成する。

**2. Pages プロジェクトを作成（user アプリ）**

```
Cloudflare ダッシュボード
→ Workers & Pages
→ Create
→ Pages
→ Connect to Git
→ GitHub リポジトリを選択（Eiger-WebApp）
```

ビルド設定を以下のように入力する：

```
Project name:        eiger-user
Production branch:   main
Root directory:      frontend
Build command:       npm ci && npm run build:user
Build output dir:    apps/user/dist
```

**3. Pages プロジェクトを作成（admin アプリ）**

同じ手順で admin 用プロジェクトも作成する：

```
Project name:        eiger-admin
Production branch:   main
Root directory:      frontend
Build command:       npm ci && npm run build:admin
Build output dir:    apps/admin/dist
```

**4. SPA ルーティングの設定**

React Router を使っているため、リロード時に 404 にならないよう各アプリの `public/` に `_redirects` ファイルを追加する。

```
# frontend/apps/user/public/_redirects
/* /index.html 200
```

```
# frontend/apps/admin/public/_redirects
/* /index.html 200
```

**5. 環境変数の設定（user アプリのみ）**

```
Cloudflare ダッシュボード
→ eiger-user プロジェクト
→ Settings
→ Environment variables
```

| 変数名 | 値 |
|---|---|
| `VITE_LIFF_ID` | LINE LIFF アプリの ID（LIFF 登録後に設定） |
| `VITE_GAS_CIRCLE_SHEET_URL` | GAS Web アプリ（サークル申請時の本名・学籍番号の書き込み）の URL |
| `VITE_LINE_OFFICIAL_ACCOUNT_URL` | 公式 LINE の友だち追加 URL（サークル申請で未追加の人に案内する） |

---

## Railway（バックエンド）

### 採用理由

- Go の常駐サーバーが必要（Render 無料枠は15分無操作でスリープ → LINE ログイン時にタイムアウト）
- Hobby プラン（$5/月）に $5 クレジットが付与される
- このアプリの規模では実際の使用量は $0.10/月 程度のため **実質無料**

### 初期設定手順

**1. Railway アカウント作成・Hobby プラン登録**

https://railway.app にアクセスし、GitHub アカウントでログイン。
Hobby プランに登録する（クレジットカード登録が必要）。

**2. Spending Limit を設定（勝手に課金されないために必須）**

```
Railway ダッシュボード
→ Account Settings
→ Usage
→ Spending Limit を $5 に設定
→ Notification（通知メール）もオンにする
```

上限に達するとサービスが停止し、それ以上は課金されない。

**3. プロジェクトを作成**

```
Railway ダッシュボード
→ New Project
→ Deploy from GitHub repo
→ Eiger-WebApp を選択
→ backend ディレクトリを指定
```

**4. 環境変数の設定**

```
Railway プロジェクト
→ Variables
```

| 変数名 | 値 |
|---|---|
| `DB_USER` | Neon の DB ユーザー名 |
| `DB_PASSWORD` | Neon の DB パスワード |
| `DB_NAME` | Neon の DB 名 |
| `DATABASE_URL` | Neon の接続文字列 |
| `JWT_SECRET_KEY` | JWT 署名鍵（任意の文字列） |
| `LINE_CHANNEL_ID` | LINE Login チャネル ID |
| `LINE_CHANNEL_SECRET` | LINE Login チャネルシークレット |
| `LIFF_ID` | LIFF アプリの ID |

---

## Neon（PostgreSQL）

### 初期設定手順

**1. Neon アカウント作成**

https://neon.tech にアクセスしてアカウントを作成する。

**2. プロジェクト・データベースを作成**

```
Neon ダッシュボード
→ New Project
→ Project name: eiger
→ Database name: eiger_db
→ リージョン: Asia Pacific（Tokyo）
```

**3. 接続文字列を取得**

ダッシュボードの「Connection Details」から接続文字列をコピーし、Railway の `DATABASE_URL` に設定する。

```
postgres://eiger:<password>@<host>.neon.tech/eiger_db?sslmode=require
```

### 無料枠

| 項目 | 上限 |
|---|---|
| ストレージ | 0.5GB |
| コンピュート | 191時間/月 |
| プロジェクト数 | 1 |

このアプリの規模では無料枠で十分。

---

## LIFF 登録

LIFF の Endpoint URL にはデプロイ済みの **HTTPS URL** が必要なため、**Cloudflare Pages へのデプロイ完了後** に行う。

### 登録手順

```
1. Cloudflare Pages デプロイ完了
   → eiger-user の URL を確認（例: https://eiger-user.pages.dev）

2. LINE Developers コンソール（https://developers.line.biz）
   → プロバイダーを作成
   → LINE Login チャネルを作成
   → LIFF タブ → 「追加」
   → Endpoint URL に https://eiger-user.pages.dev を設定
   → 発行された LIFF ID をメモ

3. LINE_CHANNEL_ID・LINE_CHANNEL_SECRET を Railway の環境変数に設定

4. VITE_LIFF_ID を Cloudflare Pages の環境変数に設定
   → Cloudflare Pages で再デプロイ（環境変数変更後は手動デプロイが必要）
```

---

## デプロイ順序

```
1. Neon でデータベース作成 → 接続文字列を取得
2. Railway にバックエンドをデプロイ → API の URL を確認
3. Cloudflare Pages に user・admin をデプロイ → URL を確認
4. LINE Developers で LIFF 登録 → LIFF ID を取得
5. 各サービスの環境変数を設定して動作確認
```
