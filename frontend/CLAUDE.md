# フロントエンド作業ルール

## 構成

```
frontend/
├── apps/
│   ├── user/    # ユーザー向けアプリ (@eiger/user)
│   └── admin/   # 管理画面アプリ (@eiger/admin)
├── packages/
│   └── shared/  # 共通コンポーネント・ロジック
└── gen/         # OpenAPI → TypeScript 型定義（手を加えない）
```

## 技術スタック

- React 18 / TypeScript / Vite
- TanStack Query（サーバー状態管理）
- React Router v6
- Vitest + Testing Library（テスト）

## 変更してよい範囲（エンジニア以外が AI と変更する場合）

フロントエンドは、ユーザーに近いメンバーが AI と一緒に継続的に改善していく前提で運用する。

### 判断基準：新しい API が必要か

| 判断 | 条件 | 例 |
|------|------|----|
| **自由に変更してよい** | 既存の API（`gen/` に生成済みのフック・型）だけで実現できる | 配置・文言・色の変更、並び替え・絞り込み、既存データの表示追加、確認ダイアログ、既存機能を組み合わせた新ページ |
| **エンジニアに相談** | 新しい API・DB 変更が必要／権限・認証に関わる／個人情報など「見せてよいか」の判断が要る | コメント機能の追加、管理者限定ボタン、他ユーザーの情報表示 |

迷ったら「`gen/` と保護ゾーンのファイルを変更せずに実現できるか」で判断する。変更が必要になった時点で作業を止め、エンジニアに相談する。

### 保護ゾーン（エンジニアのレビュー必須・AI は変更しない）

```
frontend/gen/                          # OpenAPI 生成コード
frontend/packages/shared/src/api/      # HTTP クライアント
frontend/packages/shared/src/contexts/ # 認証状態
frontend/packages/shared/src/errors/   # エラー処理の共通基盤
frontend/apps/*/src/app/guards/        # 認証ガード
frontend/apps/*/src/app/providers.tsx  # Provider 構成
```

上記以外（`features/`・`pages/`・`layouts/`・`packages/shared/src/components/` など）は自由ゾーンとする。保護ゾーンは `.github/CODEOWNERS` でレビュー必須にしている。

### 自由ゾーンでのルール

- **サーバーとのやりとりは `features/*/hooks/` だけに書く**（ESLint で強制：`@eiger/gen`・`@eiger/shared/api` は hooks 以外から import できない）
  - hooks は自由に変更してよい。ただし使ってよいのは `gen/` に**既にある**フック・型のみ
  - hooks を変更した PR には CI が警告を出す。プレビュー環境で該当画面の動作を確認してからマージする
  - hooks を変更したら、その hooks のテストも合わせて更新する
- `pages/`・`components/` には API と関係ないものだけを置く：画面遷移、ローディング・エラー表示、モーダル開閉などの画面内の状態、取得済みデータの並び替え・絞り込み
- 新機能のアイデアは、ダミーデータでプロトタイプ画面まで作ってよい。新しい API が必要な部分はエンジニアにつないでもらう

## features と pages の責務分担

### features（機能モジュール）

各機能は `src/features/<feature-name>/` 以下に配置する。

```
features/<feature-name>/
├── index.tsx        # 公開窓口（コンポーネント・フック・型を再エクスポートする）
├── hooks/           # データと操作を用意する：API 呼び出し・データ変換・キャッシュ更新
├── components/      # 受け取ったものを表示する：props で受け取り、操作は受け取った関数を呼ぶ
└── types/           # 画面で扱う型（API の型を camelCase などに変換したもの）
```

- その機能に**特化したUI・ロジックのみ**を持つ
- hooks は「呼ぶだけで使える」形で返す（例：`apply()` を呼べば参加申請とキャッシュ更新まで終わる）
- 画面遷移は hooks に書かず、呼び出し側（pages・components）で行う。完了後の処理が必要なら `onSuccess` を受け取る
- `index.tsx` からのみ外部に公開する（内部実装は外から直接 import しない）

### pages（ページコンポーネント）

- ルートに 1:1 で対応するコンポーネントを置く
- **hooks と components を import して組み立てるだけ**にする（URL パラメータの取得 → hooks を呼ぶ → 結果を components に渡す）
- ページ固有のUI（戻るボタン・ヘッダー等）はここに書く

```tsx
// pages/EventPage.tsx の例
import { useParams } from 'react-router-dom'
import { EventPage as EventFeature, useEventPageData } from '../features/event'

export function EventPage() {
  const { circleId, eventId } = useParams()
  const { isLoading, event, myStatus, confirmedMembers, apply, isApplying } =
    useEventPageData(circleId ?? '', eventId ?? '')

  if (isLoading || !event) return <div role="status">Loading...</div>

  return (
    <EventFeature
      event={event}
      myStatus={myStatus}
      confirmedMembers={confirmedMembers}
      isLoading={isApplying}
      onApply={apply}
    />
  )
}
```

## テスト方針

見た目（文言・配置・色）はどんどん変わる前提なので、**見た目のテストは書かない**。壊れたら困るものだけをテストする。

| 守るもの | 手段 |
|----------|------|
| サーバーとのやりとり | `features/*/hooks/` の単体テスト（`xxx.test.ts` を hooks の隣に置く） |
| 画面上のロジック | 並び替え・表示の出し分け判定などは純粋関数に切り出して単体テスト |
| 自由ゾーン全般 | 型チェック・lint・ビルド（テストを書かなくても CI で検知される） |
| 見た目 | プレビュー環境で人が確認する |
| 重要な導線 | E2E を少数だけ（ログイン → 登録 → 参加申請 など） |

- E2E で使う要素には `data-testid` を付ける。**`data-testid` は消さない・変えない**（配置や文言を変えても E2E が壊れないようにするため）
- 下記の TDD フローは hooks と、切り出した純粋関数に適用する

## TDD フロー（フロントエンド）

### 1. コンポーネント・関数設計（Claude）

実装前に以下を決める。

- Props の型定義
- 表示すべき状態（ローディング・エラー・成功）
- ユーザー操作とその副作用

### 2. テスト骨格を先に作成（Claude）

```tsx
// features/login/components/LoginForm.test.tsx
import { render, screen } from '@testing-library/react'
import { LoginForm } from './LoginForm'

// テスト対象1つ = トップレベル describe 1つ → 正常系/異常系 → it（詳細は document/tests/tests.md）
describe('LoginForm', () => {
  describe('正常系', () => {
    it('フォームが正しく表示される', () => {
      // Arrange
      // TODO: render

      // Act / Assert
      // TODO: 要素の存在を検証
    })

    it('送信時に onSubmit が呼ばれる', () => {
      // Arrange / Act / Assert
    })
  })

  describe('異常系', () => {
    it('入力が空のとき送信できない', () => {
      // Arrange / Act / Assert
    })
  })
})
```

### 3. 実装（Copilot）

テストが Red の状態でコンポーネントを実装し、Green にする。

## ルール

- `gen/` 配下のファイルは編集しない
- **実装ファイルより先にテストファイルを作成する**
- 単体テストはコンポーネントのそばに `xxx.test.tsx` として置く
- 共通コンポーネントは `packages/shared/` に置く
- 関数の中身の詳細実装は Copilot に委ねる
