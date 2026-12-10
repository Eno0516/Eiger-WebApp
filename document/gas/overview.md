# GAS（Google Apps Script）概要

## 役割

GAS はバックエンドを経由させたくない個人情報（本名・学籍番号）の Sheets 書き込みを担当する。
アプリバックエンド（Go）は個人情報に一切触れない。

## 責務の分担

| 処理 | 担当 | 理由 |
|---|---|---|
| 本名・学籍番号 → Global Sheet | GAS | 個人情報をバックエンドに通さない |
| 本人確認（LINE の ID トークンの検証） | GAS | 他人の ID を書き込ませない |
| display_name → DB | バックエンド（Go） | 個人情報ではない、API で管理 |
| 大学・学部・学科・学年 | 未決（[sign_up.md](../features/feature/sign_up.md) の未決事項を参照） | DB か Sheet か、決めていない |
| Global Sheet → Circle Sheet コピー | GAS | 個人情報の連鎖、バックエンド不要 |

## フロントエンドからの呼び出し方式

フロントエンドが GAS とバックエンドを、**順番に**呼び出す（JWT は GAS に渡さない。GAS には、代わりに LINE の ID トークンを渡して本人確認する）。

```
フロント（/sign_up ページ）
  ├─ 1. GAS web app を呼ぶ（本名・学籍番号・LINE の ID トークン）
  │     └─ GAS が ID トークンを検証し、line_user_id をキーに Global Sheet へ upsert
  └─ 2. POST /auth/signup（display_name + JWT）
        └─ バックエンドが display_name を更新・is_registered = true
```

GAS が失敗したときは、バックエンドを呼ばない（シートに書けていないのに `is_registered = true` になることを防ぐ）。

サークル参加時：

```
フロント（サークル申し込み後）
  ├─ POST /circles/{id}/apply → バックエンドで circle_members 作成
  └─ GAS web app を呼ぶ（app UUID + circle_sheets_id）
        └─ GAS が Global Sheet から本名を検索 → Circle Sheet に書き込む
```

## GAS web app 一覧

| web app | エンドポイント定義 |
|---|---|
| 初期登録データ書き込み | [global_sheet.md](global_sheet.md) |
| サークルシートへのコピー | [circle_sheet.md](circle_sheet.md) |
