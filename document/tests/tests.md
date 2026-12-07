# テスト戦略

## 全体構成

```
E2E テスト（tests/e2e/）
    ↑ 実ブラウザ + 実サーバー + 実 DB
─────────────────────────────────────────
Backend                      Frontend
  Integration テスト            Component テスト
  API テスト                    Unit テスト（hooks・純粋関数）
  Unit テスト
```

---

## テストの書き方

### テストの構成（1テスト対象 = 1テスト関数）

単体テストは **テスト対象の関数・メソッド1つにつき、トップレベルのテスト関数を1つ** 作る。
その中を `t.Run` で **正常系 / 異常系 → 具体的なケース** の階層に分ける。

```
Test{型名}_{メソッド名}      ← テスト対象1つ（関数なら Test{関数名}）
├── 正常系
│   ├── {ケース名}            ← AAA はここに書く
│   └── {ケース名}
└── 異常系
    └── {ケース名}
```

```go
func TestTokenBlacklistRepository_Add(t *testing.T) {
    t.Run("正常系", func(t *testing.T) {
        t.Run("jtiがプレフィックス付きキーで保存される", func(t *testing.T) {
            // Arrange
            // Act
            // Assert
        })
    })

    t.Run("異常系", func(t *testing.T) {
        t.Run("Redisに接続できない場合エラーを返す", func(t *testing.T) {
            // Arrange
            // Act
            // Assert
        })
    })
}

func TestTokenBlacklistRepository_IsBlacklisted(t *testing.T) {
    // 同様の構成
}
```

**ルール**

- 型の全メソッドを1つのテスト関数にまとめない（メソッドごとに関数を分ける）
- `正常系` / `異常系` の階層は、ケースが少なくても必ず入れる（該当ケースがなければその階層は省略可）
- 外側の `t.Run` には分類以外の処理を書かず、AAA は一番内側の `t.Run` に書く
- ケース名は「条件 + 期待結果」を日本語で書く（例: `未登録のjtiはfalseを返す`）
- **テスト対象以外のメソッドで Arrange / Assert しない**。モックや miniredis などを直接操作して準備・検証する
  - 例: `Add` のテストで `IsBlacklisted` を使って検証しない（`IsBlacklisted` のバグで `Add` のテストまで落ちるため）
- 入力値だけが異なるケースが多い場合（バリデーション等）は、ケース階層の中でテーブル駆動にしてよい

**正常系 / 異常系の分け方**

| 分類 | 含めるケース |
|------|-------------|
| `正常系` | 想定どおりの入力・状態で、目的の処理が成功する（データが空で空配列が返る、ローディング表示なども含む） |
| `異常系` | 処理が失敗・拒否される（エラーが返る、不正な入力、存在しない、権限がない、未認証、disabled で操作が効かない など）。Frontend ではエラー状態の表示（バリデーションエラー・`error` prop）や disabled 状態も含む |

**テスト種別ごとの「テスト対象1つ」**

| 種別 | テスト対象 | トップレベルの名前 |
|------|-----------|-------------------|
| Backend Unit | 関数・メソッド | `Test{型名}_{メソッド名}` / `Test{関数名}` |
| Backend API | エンドポイント1つ | `Test{操作名}API`（例: `TestCreateEventAPI`） |
| Backend Integration | Repository のメソッド1つ | `Test{型名}_{メソッド名}`（例: `TestEventRepository_Create`） |
| Frontend | コンポーネント・hook・関数1つ | `describe('{名前}')` |

- Integration テストは実 DB を使うため、**検証に他のメソッドを使ってよい**（例: `Create` の結果を `FindByID` で確認する）

**メソッドごとに関数を分ける理由**

- 「トップレベル関数 = テスト対象1つ」で、関数・メソッドを問わずルールが統一できる
- 1関数が巨大化・深いネストになるのを防ぐ
- setup や変数がメソッド間で共有されず、テスト同士が依存しない
- VSCode の run/debug test や CI レポートがメソッド単位で扱える
- 1メソッドのテストが大きく枝分かれして書きにくい場合、それは **メソッドの責務が大きすぎるサイン**。テストを工夫する前に実装の分割を検討する

```go
// 実行例
go test -run TestTokenBlacklistRepository_Add ./internal/infrastructure/redis/...
go test -run 'TestTokenBlacklistRepository_Add/異常系' ./internal/infrastructure/redis/...
```

### AAA（Arrange-Act-Assert）形式

全テストケース（一番内側の `t.Run`）は **AAA 形式** で記述する。

```go
t.Run("ユーザーが存在する場合ユーザーを返す", func(t *testing.T) {
    // Arrange — テストに必要なデータ・モック・依存を準備する
    repo := &mockUserRepo{...}
    uc   := NewXxxUseCase(repo, ...)

    // Act — テスト対象の処理を1回だけ実行する
    out, err := uc.Execute(ctx, input)

    // Assert — 結果を検証する
    require.NoError(t, err)
    assert.Equal(t, want, out.Field)
})
```

- 各ブロックは `// Arrange` `// Act` `// Assert` のコメントで明示する
- Act は原則1行（複数の副作用を一度に検証しない）
- **1ケース1テスト**：1 つの `it` で確かめる結果は 1 つにする。ケース名に「〜し、〜する」と結果が 2 つ入るなら、`it` を分ける（同じ結果を複数の `expect` で確かめるのはよい。例: 一覧の各行が表示される）
- Assert は期待値を先に書く（`want`, `got` の順）

---

## Backend

### テスト種別一覧

| 種別 | 配置 | build tag | DB | 使用する Repository |
|------|------|-----------|-----|---------------------|
| **Unit テスト** | `internal/usecase/*/` | なし | ❌ 不要 | `repository/memory` |
| **API テスト** | `tests/api/` | `api` | ❌ 不要 | `repository/memory` |
| **Integration テスト** | `tests/integration/` | `integration` | ✅ 実 PostgreSQL | `repository/postgres` |

### Unit テスト

- UseCase のビジネスロジックを検証する
- `repository/memory` を DI するため DB 不要
- バリデーション・重複チェック・エラーハンドリング等を網羅する

### API テスト

- HTTP のインターフェース（スキーマ・ステータスコード・エラー形式）を検証する
- **実 DB には繋がない**。`repository/memory` を DI してサーバーを起動する
- フロントエンドとの契約が崩れていないことを確認するのが目的

```go
//go:build api

func TestCreateUser_API(t *testing.T) {
    repo := memory.NewUserRepository()
    uc := user.NewCreateUserUseCase(repo)
    handler := httphandler.NewUserHandler(uc, logger)
    router := httphandler.NewRouter(handler, logger)

    srv := httptest.NewServer(router)
    defer srv.Close()
    // ...
}
```

**DB をモックする理由：**
- DB の状態に依存しないのでテストが安定する
- 外部サービス（PostgreSQL）なしで CI が完結する
- 検証したいのは「HTTP の契約」であり DB の永続化ではない

### Integration テスト

- 複数層をまたいで実際の PostgreSQL と通信する
- testcontainers などで DB コンテナを起動して使う
- DB スキーマ・マイグレーション・トランザクションの整合性を確認するのが目的
- **実 DB を使う唯一の Backend テスト**

### build tag の使い方

```bash
# Unit テストのみ（普段の開発）
go test ./...

# API テスト
go test -tags=api ./tests/api/...

# Integration テスト
go test -tags=integration ./tests/integration/...
```

---

## Frontend

### テストの構成

Backend と同じく **テスト対象1つ = トップレベルの `describe` 1つ** とし、`正常系` / `異常系` → `it` の階層にする。

```tsx
describe('Button', () => {
  describe('正常系', () => {
    it('children をレンダリングする', () => {
      // Arrange
      // Act
      // Assert
    })

    it('クリックで onClick ハンドラが呼ばれる', async () => {
      // Arrange / Act / Assert
    })
  })

  describe('異常系', () => {
    it('disabled のとき クリックしても onClick が呼ばれない', async () => {
      // Arrange / Act / Assert
    })
  })
})
```

- 「表示」「操作」などの観点は `describe` にせず、`it` の名前で表す
- `beforeEach` などの共通 setup はトップレベルの `describe` 直下に置く
- 1ファイルに複数のテスト対象（例: コンポーネントとその hook）がある場合は、トップレベルの `describe` を対象ごとに分ける

### テスト種別一覧

| 種別 | 対象 | DB・API | モック方法 |
|------|------|---------|-----------|
| **Unit テスト** | `features/*/hooks/`・純粋関数（`features/*/utils/` など） | ❌ 不要 | `@eiger/gen` を `vi.mock` |
| **Component テスト** | 個別コンポーネント（操作・状態による出し分け） | ❌ 不要 | props で渡す（API には触れない） |

フロントエンドの画面（文言・配置・色）はユーザーに近いメンバーが継続的に変える前提のため、**見た目だけのテストは書かない**（方針の詳細は `frontend/CLAUDE.md`「テスト方針」）。

| 書く | 書かない |
|------|----------|
| 操作でコールバックが呼ばれる、状態（ローディング・disabled・エラー・ステータス）による出し分け、バリデーション、渡したデータが表示される | 固定の文言・見出し・説明文があること、要素がレンダリングされること、スタイル（色・ボーダー・variant の見た目） |

### Unit テスト

- サーバーとのやりとり（`features/*/hooks/`）：API の呼び出し引数・データ変換・キャッシュ無効化を検証する
- 純粋関数：遷移先の決定・並び替え・表示の出し分け判定などは関数に切り出して検証する（例: `resolveRedirectUrl`）
- `renderHook` を使う場合、JSX を含む wrapper を書くならファイル拡張子を `.test.tsx` にする

### Component テスト

- 単一コンポーネントのインタラクションと状態による出し分けを検証する
- コンポーネントは props を受け取って表示するだけなので、API のモックは不要

### Page テスト（書かない）

- `pages/` は hooks と components を組み立てるだけなので、テストを置かない
- ページをまたぐ導線は E2E で検証する

---

## E2E テスト

| 配置 | ツール | DB | サーバー |
|------|--------|----|---------|
| `tests/e2e/` | Playwright 等 | ✅ 実 PostgreSQL | ✅ 実サーバー |

- 実ブラウザ + 実バックエンド + 実 DB で本番に近い環境で検証する
- ユーザーの主要導線（ログイン・登録・操作）を網羅する
- 実行コストが高いため、重要なフローのみに絞る

### 書き方（BDD：Given / When / Then）

E2E は **BDD 風に Given / When / Then の形** で書く。単体テストの AAA と対応する（Given = Arrange、When = Act、Then = Assert）。

```gherkin
Feature: イベントへの参加申請

  Scenario: 登録済みユーザーがイベントに参加申請すると審査中になる
    Given 登録済みユーザーとしてログインしている
    When イベント詳細ページを開く
    And フォームに回答する
    Then 参加状況が「審査中」になる
```

- 1 Scenario = 1 導線。Given は前提の状態、When はユーザーの操作、Then は結果だけを書く
- シナリオの文は**ユーザーの言葉**で書く（ボタンの色や配置など見た目の詳細は書かない）
- 要素は `data-testid` で探す。文言・配置を変えてもテストが壊れないようにするため、`data-testid` は消さない・変えない
- LINE ログインは操作しない。E2E 用にトークンを作ってブラウザに入れる（下記「ログインとテストデータ」）

### ログインとテストデータ

| 仕組み | 内容 |
|--------|------|
| `loginAs(種類)` | ユーザーを DB に作り、バックエンドと同じ形式の JWT を `E2E_JWT_SECRET_KEY` で署名して `localStorage`（`auth_token`）に入れる。種類は `new_user` / `registered_user` / `circle_admin` / `system_admin` |
| `seed` | ユーザー・サークル・イベント・参加者を DB に直接作る。シナリオの終わりに、作ったもの（と名前が `E2E ` で始まるサークル）を消す |

| 環境変数 | 既定値 | 内容 |
|----------|--------|------|
| `E2E_USER_URL` | `http://localhost:5173` | ユーザー向けアプリ |
| `E2E_ADMIN_URL` | `http://localhost:5174` | 管理画面 |
| `E2E_DATABASE_URL` | `postgres://eiger:eiger_pass@localhost:5432/eiger_db` | バックエンドと同じ DB |
| `E2E_JWT_SECRET_KEY` | `dev_secret_changeme` | バックエンドの `JWT_SECRET_KEY` と同じ値 |

### 構成（Playwright + playwright-bdd）

```
tests/e2e/
├── features/            # シナリオ（Given / When / Then）。誰でも読み書きできる
│   ├── user/
│   └── admin/
├── steps/               # シナリオの各文に対応する操作コード
│   ├── fixtures.ts      # ログイン（loginAs）・テストデータ準備（seed）・ステップ間の値の受け渡し（ctx）
│   ├── testids.ts       # E2E が使う data-testid の一覧（画面との約束）
│   ├── common.steps.ts  # 複数のシナリオで使うステップ
│   ├── user/
│   └── admin/
└── playwright.config.ts
```

```bash
cd tests/e2e
npm run test       # シナリオからテストを生成して実行する
npm run gen        # 生成だけ行う（ステップが足りないシナリオがあるとエラーになる）
npm run typecheck
```

- 実装中のシナリオには `@wip` タグを付ける。テストは生成される（ステップの不足は検知される）が、実行時は fixme 扱いになる。ステップを実装したら外す
- 新しい `data-testid` が必要になったら `steps/testids.ts` に追加し、画面側にも付ける
