# Circle Sheet — サークル申請時の個人情報の書き込み

## 概要

サークルに参加申請するとき、**本人が入力した本名・学籍番号**を、そのサークル専用のスプレッドシート（Circle Sheet）へ書き込む GAS web app。
フロントエンドから直接呼ばれる。バックエンド（Go）は個人情報に触れない。

- 個人情報の置き場は Circle Sheet のみ（サークルごとに分かれる。Global Sheet は無い）
- 閲覧は、そのサークルの admin だけ（Google スプレッドシートの共有設定で、個別に「閲覧者」として共有する）
- 承認済みメンバーかどうかは **アプリ DB** が持つ。シートは「申請者が自己申告した情報」であり、承認の根拠にしない

## Circle Sheet スキーマ

| 列 | カラム名 | 型 | 説明 |
|---|---|---|---|
| A | line_user_id | string | LINE の `sub`（ID トークンの検証結果）。キー |
| B | real_name | string | 本名 |
| C | student_id | string | 学籍番号 |
| D | created_at | datetime | 初回の書き込み日時（GAS が付与） |
| E | updated_at | datetime | 最終更新日時（GAS が付与） |

## GAS web app エンドポイント

### POST（doPost）

**リクエスト（JSON body）**

```json
{
  "id_token": "<liff.getIDToken() の値>",
  "circle_key": "<アプリのサークル ID>",
  "real_name": "山田太郎",
  "student_id": "2023001"
}
```

- `circle_key` は、アプリのサークル ID（`circles.id`。シートの ID ではない）。
- `line_user_id`・JWT・スプレッドシート ID は、リクエストに **含めない**。

**レスポンス**: `{ "status": "ok" }` または `{ "status": "error", "message": "..." }`（入力値・シートの内容は含めない）

## 処理の流れ

1. `id_token` を LINE の検証 API に渡し、GAS 自身が本物か確認する（`client_id` はチャネル ID）。失敗 → `status: error`
2. 検証結果の `sub` を `line_user_id` とする
3. `circle_key` を、GAS の対応表（スクリプトプロパティ `CIRCLE_SHEETS`）で、シートの ID に引く。無ければ `status: error`
4. `line_user_id` で既存の行を探す。あれば更新、なければ追加（**upsert**）
5. `status: ok` を返す

## 安全の考え方

| 点 | 内容 |
|---|---|
| 読み出し | 読み出し用のエンドポイント（`doGet`）は作らない。レスポンスにシートの内容を含めない。公開 URL が知られても、読めない |
| 書き込み先 | フロントに決めさせない。`circle_key` から GAS の対応表で引く |
| 書ける内容 | 検証済みの本人の行だけ（キーが `sub`）。他人の行は書けない |
| 偽の申請 | 誰かが他のサークルのシートに自分の名前を書くことは可能。シートは「申請者リスト」と見なし、承認はアプリ DB で行う |
| 排他 | `LockService` で行位置のかち合いを防ぐ |
| ログ | 本名・学籍番号を出力しない |

禁止: シートの内容を返す処理の追加（この前提が崩れると、公開 URL から読めてしまう）。

## admin による突き合わせ

シートの行のキーは `line_user_id`。突き合わせは、**admin のブラウザ上**で行う（バックエンドは本名・学籍番号に触れない）。

1. admin が、自分の Google アカウントでログインする（Google Identity Services。スコープは `spreadsheets.readonly`）
2. フロントが、admin の権限で Sheets API を直接呼び、Circle Sheet の行を読む（シートを共有されていない人は読めない）
3. フロントが、バックエンドから自分のサークルの申請者・メンバー（あだ名・大学・学部・学年・承認状態・`line_user_id`）を取得する
4. フロントが `line_user_id` で突き合わせ、「本名・学籍番号・あだ名・承認状態」の一覧を表示する

- 読むのは admin 本人の権限なので、GAS やアプリに読み取り権限は要らない
- 本名・学籍番号は、バックエンドにも DB にも送らない（画面に表示するだけ）
- バックエンドが返す `line_user_id` は、そのサークルの admin にだけ返す
- Google の OAuth クライアント ID が必要（秘密鍵は不要）。同意画面は、利用者が少ないうちは「テスト」状態で運用できる
- 外部ライブラリは増やさず、Google のスクリプトの読み込みと REST の `fetch` で実装する

## 呼び出し順序（フロント）

1. **GAS（このエンドポイント）→ バックエンド（`POST /circles/{id}/apply`）** の順で呼ぶ
2. GAS が失敗 → バックエンドを呼ばず、再送信を促す
3. バックエンドが失敗 → 再送信を促す（GAS は upsert なので安全）

## サークル追加時の運用

1. サークル専用のスプレッドシートを作る（所有は専用の Google アカウント。admin には「閲覧者」で共有）
2. スクリプトプロパティ `CIRCLE_SHEETS`（JSON。例: `{"<サークル ID>":{"id":"<spreadsheetId>","sheet":"Eiger"}}`）に、`circle_key`・シート ID・タブ名を追加する（タブ名を変えたら、ここも直す。`sheet` を省略すると先頭のタブ）
3. アプリの DB には、通常どおりサークルを作る（`circle_key` は、そのサークルの ID。新しい列は不要）

## セットアップ手順

1. **専用の Google アカウント**で、サークルのスプレッドシートを作る（タブ名は、サークル名（例: `Eiger`）。見出し: `line_user_id, real_name, student_id, created_at, updated_at`）
2. 同じアカウントで [Apps Script](https://script.google.com) を新規作成し、[`gas/circle_sheet/Code.gs`](../../gas/circle_sheet/Code.gs) を貼り付ける
3. 「プロジェクトの設定 → スクリプト プロパティ」に追加する

   | キー | 値 |
   |---|---|
   | `LINE_CHANNEL_ID` | LINE Login チャネルの Channel ID |
   | `CIRCLE_SHEETS` | `{"<circle_key>":{"id":"<spreadsheetId>","sheet":"<タブ名>"}}` |

4. エディタで `doPost` を 1 回実行し、権限を承認する（エラーになってよい）
5. 「デプロイ → 新しいデプロイ → ウェブアプリ」。実行ユーザー: **自分**、アクセス: **全員**
6. 表示された `…/exec` の URL を、環境変数 `VITE_GAS_CIRCLE_SHEET_URL`（Vercel と `frontend/apps/user/.env`）に設定する
7. サークルの申請画面から送信し、シートに行が入ること、再送信しても行が増えず更新されることを確認する

注意: コードを直したら「デプロイを管理 → 編集 → 新バージョン」で更新する（URL は変わらない）。スクリプトの編集権限を持つ人は、全データとプロパティを見られるため、最小限にする。
