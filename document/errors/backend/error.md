# バックエンド エラーハンドリング設計

分類と扱いの基準は [../policy.md](../policy.md) を参照する。ここでは本体（`backend/`）の実装の書き方を定める。
車の予約（ミニアプリ）は、domain のエラーを handler の表で変換する。

## 基本方針

- 内部のエラー（`pkg/apperrors`）は、何が起きたか（Kind と Code）を持つ。HTTP のステータスや利用者向けの文言は持たない
- handler が、Kind をステータスに、Code を文言に、表で変換する（`internal/controller/error_response.go`）
- 原因のエラーは利用者に返さず、ログにだけ出す

## 各層の責務

| 層 | エラーに対してやること | やってはいけないこと |
|---|---|---|
| `domain/entity` | `errors.New()` でドメインのエラーを定義する | HTTP の都合を持たせる |
| `repository` | 「対象がない」「重複」は `apperrors.ErrNotFound` / `ErrConflict` にする。それ以外はそのまま返す | 利用者向けの判断をする |
| `usecase` | 意味を決めて、型付きのコンストラクタで包む | ステータスや文言を決める |
| `handler / controller` | 表で変換して返し、記録する | `err.Error()` をそのまま返す |

usecase がすべての失敗を包むようにする作業は、途中（issue #115）。

## 種類とコンストラクタ

| Kind | コンストラクタ | ステータス |
|---|---|---|
| `KindInvalid` | `apperrors.Invalid(code, err)` | 400 |
| `KindUnauthorized` | `apperrors.Unauthorized(code, err)` | 401 |
| `KindForbidden` | `apperrors.Forbidden(code, err)` | 403 |
| `KindNotFound` | `apperrors.NotFound(code, err)` | 404 |
| `KindConflict` | `apperrors.Conflict(code, err)` | 409 |
| `KindInternal` | `apperrors.Internal(何をしていたか, err)` | 500 |
| `KindUnknown`（包まれていないエラー） | なし | 500 |

判定には `apperrors.KindOf(err)` と `apperrors.CodeOf(err)` を使う。`fmt.Errorf("...: %w", err)` で文脈を足しても取り出せる。

## コードを足すとき

1. `pkg/apperrors/errors.go` に定数を足す。コードは画面との約束なので、後から変えない
2. `internal/controller/error_response.go` の表に文言を足す

## コード例

```go
// repository: 「対象がない」だけを決まったエラーにする
if errors.Is(err, pgx.ErrNoRows) {
    return nil, apperrors.ErrNotFound
}

// usecase: 意味を決めて包む
if existing != nil {
    return nil, apperrors.Conflict(apperrors.CodeAlreadyApplied, nil)
}
if err := uc.repo.Create(ctx, p); err != nil {
    return nil, apperrors.Internal("create participant", err)
}
```
