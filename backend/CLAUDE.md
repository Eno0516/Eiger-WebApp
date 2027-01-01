# バックエンド作業ルール

## アーキテクチャ

- **Clean Architecture + DDD**
- 依存の方向: `handler → usecase → domain ← repository`

## 構成

```
backend/
├── cmd/server/          # エントリーポイント
├── gen/                 # 自動生成コード（手を加えない）
├── internal/
│   ├── controller/      # gen の interface を実装する（HTTP の関心事なし）
│   ├── usecase/         # ビジネスロジック
│   ├── domain/          # Entity / ValueObject / Repository interface
│   ├── handler/         # oapi-codegen が生成するルーティング層
│   ├── repository/      # Repository interface の実装
│   └── infrastructure/  # DB・外部サービスの具体実装
└── pkg/                 # 外部公開可能なユーティリティ
```

## 技術スタック

- Go 1.25 / chi / PostgreSQL (pgx)
- oapi-codegen（OpenAPI → Go コード自動生成）
- golang-migrate（マイグレーション）
- zerolog（ログ）/ viper（設定管理）

## エラーハンドリングパターン

分類と扱いの基準は [document/errors/policy.md](../document/errors/policy.md)、実装の書き方は [document/errors/backend/error.md](../document/errors/backend/error.md) を参照する。

内部のエラー（`pkg/apperrors`）は、何が起きたか（Kind と Code）を持つ。HTTP のステータスと利用者向けの文言は **handler 層** が表で決める。

### 各層の責務

| 層 | やること | やらないこと |
|---|---|---|
| `domain/entity` | `errors.New()` でドメインエラーを定義する | HTTP の都合を持たせる |
| `repository` | 「対象がない」「重複」を `apperrors.ErrNotFound` / `ErrConflict` に変換し、それ以外はそのまま返す | ビジネスロジックを書く |
| `usecase` | 意味を決めて、型付きコンストラクタで包む | ステータスや文言を決める |
| `handler/controller` | 表（`internal/controller/error_response.go`）で変換して返し、記録する | `err.Error()` をクライアントへ返す |

### コンストラクタ（`pkg/apperrors`）

```go
apperrors.Invalid(code, err)      // 400
apperrors.Unauthorized(code, err) // 401
apperrors.Forbidden(code, err)    // 403
apperrors.NotFound(code, err)     // 404
apperrors.Conflict(code, err)     // 409
apperrors.Internal(op, err)       // 500（op は何をしていたか）

apperrors.KindOf(err) // AppError でなければ KindUnknown（500）
apperrors.CodeOf(err) // AppError でなければ CodeInternal
```

### コード例

```go
// repository: 「対象がない」だけを決まったエラーにする
if errors.Is(err, pgx.ErrNoRows) {
    return nil, apperrors.ErrNotFound
}

// usecase: 意味を決めて包む
if err := user.Validate(); err != nil {
    return nil, apperrors.Invalid(apperrors.CodeValidationFailed, err)
}
if existing != nil {
    return nil, apperrors.Conflict(apperrors.CodeAlreadyRegistered, nil)
}
if err := r.repo.Create(ctx, user); err != nil {
    return nil, apperrors.Internal("create user", err)
}
```

### ルール

1. `usecase` 層で `http.StatusXxx` や数値リテラル（`400` など）を書かない
2. `handler` 層は `err.Error()` を直接クライアントへ返さない（内部情報の漏洩防止）
3. コードを足すときは、`pkg/apperrors` の定数と `error_response.go` の文言の表の両方に足す。コードは画面との約束なので、後から変えない
4. `fmt.Errorf("...: %w", err)` で包んでも、Kind と Code は取り出せる

---

## コード骨格の書き方

Claude がファイルを作成する際は以下のフォーマットで骨格を残す。

```go
// GetUser はユーザーIDからユーザー情報を取得する。
// エラー時は domain.ErrNotFound を返す。
func (c *UserController) GetUser(ctx context.Context, req gen.GetUserRequestObject) (gen.GetUserResponseObject, error) {
    // TODO: usecase を呼び出してユーザーを取得する
    // TODO: 404 / 200 のレスポンスを返す
    panic("not implemented")
}
```

## TDD フロー（バックエンド）

### 1. 関数設計（Claude）

実装前に以下を決める。

- 関数シグネチャ（引数・戻り値）
- 正常系・エラー系の一覧
- 依存する interface（usecase / repository）

### 2. テスト骨格を先に作成（Claude）

テスト対象1つにつきトップレベルのテスト関数を1つ作り、`t.Run` で「正常系 / 異常系 → ケース」に分ける（詳細は [document/tests/tests.md](../document/tests/tests.md)）。

```go
// usecase/user/get_user_test.go
package user_test

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func TestGetUserUseCase_Execute(t *testing.T) {
    t.Run("正常系", func(t *testing.T) {
        t.Run("ユーザーが存在する場合ユーザーを返す", func(t *testing.T) {
            // Arrange
            // TODO: mock repository をセットアップ

            // Act
            // TODO: usecase を実行

            // Assert
            // TODO: 返り値を検証
        })
    })

    t.Run("異常系", func(t *testing.T) {
        t.Run("ユーザーが存在しない場合NotFoundを返す", func(t *testing.T) {
            // Arrange / Act / Assert
        })
    })
}
```

### 3. 実装（Copilot）

テストが Red の状態で実装ファイルを作成し、Green にする。

## ルール

- `gen/` 配下のファイルは編集しない（`go generate` で再生成する）
- **実装ファイルより先にテストファイルを作成する**
- 関数の中身の詳細実装は Copilot に委ねる
- 単体テストは各ファイルのそばに `xxx_test.go` として置く
- テストコードは方針とサンプル1件のみ書く（全量は Copilot に委ねる）
