# Claude 作業ルール

## 開発の進め方（テストファースト・レビューはテストのみ）

- 各タスクは **最小範囲のテストを先に書き、それを満たす実装** を書く（厳密な Red→Green→Refactor は求めない）
- 利用者は **テストだけを見てレビューする**。テストが「関数の切り方・責務分離の仕様書」として読めること
  - テスト名は振る舞いを日本語で書く（例: 「同じ時間帯に別の予約があると予約できない」）
  - 1 テスト 1 振る舞い。依存は fake / memory 実装に差し替え、境界が読み取れるようにする
  - 実装の細部はレビュー対象外。テストが緑 = 受け入れ条件
- テストと実装の両方を Claude が書く
- 依存方向・層の規約は、可能な限り **テスト（Go のアーキテクチャテスト / ESLint）で機械的に強制** する

---

## プロジェクト概要

- **目的**: サークル向けミニアプリ群を束ねる AI プラットフォーム（`platform`）と、その配下のミニアプリ（第1弾: 車の予約）
- **構成**: モノレポ（`backend/` Go、`frontend/` React・npm workspaces）
- **ミニアプリ方式**: 同一フロントアプリ内のモジュール（iframe は使わない）
- **UI**: MUI のみ（nucleus-ui は使わない）

---

## バックエンド（Go / Clean Architecture + DDD）

```
backend/
├── cmd/server/            # エントリーポイント
├── internal/
│   ├── domain/            # entity / valueobject / repository interface（外部に依存しない）
│   ├── usecase/           # ビジネスロジック（domain のみに依存）
│   ├── handler/http/      # HTTP ハンドラ・dto・middleware（usecase を呼ぶ）
│   ├── repository/        # repository 実装（memory / postgres）
│   └── infrastructure/    # config / database / logger / 外部サービス(Groq 等)
├── pkg/apperrors/         # 共通エラー
├── gen/                   # 自動生成コード（編集しない）
└── tests/                 # api / integration / e2e
```

- 依存の方向: `handler → usecase → domain ← repository`
- `domain` は他の層を import しない。`usecase` は `handler` / `repository` / `infrastructure` を import しない
- ミニアプリごとに domain / usecase / handler / repository を機能単位のサブパッケージで切る（例: `usecase/car/`）
- 単体テストは各パッケージ直下の `*_test.go`、横断テストは `tests/`

---

## フロントエンド（React / TypeScript / npm workspaces）

```
frontend/
├── apps/{user,admin}/src/
│   ├── app/               # providers / router / layouts
│   ├── pages/<name>/index.tsx   # 各ページは index.tsx 1 ファイルのみ
│   └── features/<name>/   # api / hooks / components / types（index.ts 経由で公開）
└── packages/shared/       # 共通 UI・httpClient 等
```

- **hooks と API の呼び出しは `pages/<name>/index.tsx` だけで行う**
  - `components/` は props だけで動く表示専用。hooks・API・fetch を import しない
  - `features/` は hooks と api を提供するが、呼び出すのは page のみ
  - ESLint の `no-restricted-imports` で機械的に強制する
- features の中身は **index.ts 経由でのみ** import する（相対パス・エイリアス `@features/*/*` の深い import は禁止）
  - index.ts は page が必要とするもの（hooks・表示専用コンポーネント・型）だけを公開する
  - feature 同士の依存も index.ts 経由に限る

---

## 依存関係の方針

- 外部ライブラリは **できるだけ増やさない**。標準ライブラリ・既存依存で書けるものは自前で書く
- 新規追加するときは、必要な理由（代替案と比べてなぜか）を issue / PR に書く
- 参考元（citrus）の依存は、必要になるまで移植しない（例: react-markdown, remark-gfm）

---

## 一般ルール

- 返答は **日本語** で行う
- ファイルの削除・リネームは必ず確認を取る
- `gen/` 配下のファイルは編集しない
- 1 回の指示で変更するファイルは最小限にとどめる
