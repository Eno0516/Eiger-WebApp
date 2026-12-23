# CI/CD 作業ルール

## ワークフロー構成

| ファイル | トリガー | 内容 |
|----------|----------|------|
| `backend.yml` | `backend/**` / `miniapps/**/backend/**` の変更 / 他のワークフローからの呼び出し（`workflow_call`） | Go テスト・ビルド・Docker イメージのビルド確認 |
| `backend-deploy-oci.yml` | main への push（`backend/**` / `deploy/oci/**` / `docker-compose.backend.prod.yml` の変更） | `backend.yml` のテスト → イメージを GHCR に push → OCI VM にデプロイ |
| `frontend.yml` | `frontend/**` / `miniapps/**/frontend/**` / `document/api/**` の変更 | gen/ の生成チェック・Lint・テスト・ビルド、PR で hooks 変更の警告 |
| `e2e.yml`（未作成） | `tests/e2e/**` / `backend/**` / `frontend/**` の変更 | E2E テスト |

## ルール

- `paths` フィルターを必ず設定し、関係ないCIを走らせない
- `gen/` の再生成は CI に組み込む（yaml とコードの乖離を防ぐ）
- E2E は CI の最終ゲートとして位置づける
