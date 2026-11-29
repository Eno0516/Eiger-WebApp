# Backend デプロイ（Oracle Cloud Always Free + Neon）

この手順は以下を前提にしています。

- Backend: Oracle Cloud VM 上の Docker Compose
- DB: Neon (PostgreSQL)
- Reverse Proxy/TLS: Caddy

## 1. Oracle Cloud VM の初期設定

1. Ubuntu 24.04 などで VM を作成（Always Free 対応 shape）
2. ネットワークの Ingress を開放
   - 22/tcp (SSH)
   - 80/tcp (HTTP)
   - 443/tcp (HTTPS)
3. VM 側でも UFW を使う場合は同じポートを許可

## 2. VM に Docker をインストール

```bash
sudo apt-get update
sudo apt-get install -y ca-certificates curl gnupg
sudo install -m 0755 -d /etc/apt/keyrings
curl -fsSL https://download.docker.com/linux/ubuntu/gpg | sudo gpg --dearmor -o /etc/apt/keyrings/docker.gpg
sudo chmod a+r /etc/apt/keyrings/docker.gpg

echo \
  "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.gpg] https://download.docker.com/linux/ubuntu \
  $(. /etc/os-release && echo $VERSION_CODENAME) stable" | \
  sudo tee /etc/apt/sources.list.d/docker.list > /dev/null

sudo apt-get update
sudo apt-get install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin git
sudo usermod -aG docker $USER
```

再ログイン後、`docker version` が通ることを確認してください。

## 3. アプリ配置

```bash
git clone <your-repo-url> ~/eiger
cd ~/eiger
cp .env.backend.prod.example .env.backend.prod
```

`.env.backend.prod` に最低限次を設定します。

- `DOMAIN`（例: api.example.com）
- `ACME_EMAIL`
- `DATABASE_URL`（Neon の pooler 接続文字列 + `sslmode=require`）
- `JWT_SECRET_KEY`
- `LINE_CHANNEL_ID`

## 4. 起動

```bash
docker compose -f docker-compose.backend.prod.yml --env-file .env.backend.prod up -d --build
```

確認:

```bash
docker compose -f docker-compose.backend.prod.yml --env-file .env.backend.prod ps
curl -i https://<DOMAIN>/health
```

## 5. GitHub Actions 自動デプロイ

ワークフロー: `.github/workflows/backend-deploy-oci.yml`

GitHub Secrets に以下を設定します。

- `OCI_HOST` : VM の IP/FQDN
- `OCI_USER` : SSH ユーザー名
- `OCI_SSH_KEY` : 秘密鍵（PEM）
- `OCI_PORT` : SSH ポート（通常 22）
- `OCI_APP_DIR` : VM 上のリポジトリ絶対パス（例: `/home/ubuntu/eiger`）

`main` への push で自動デプロイされます。

## 6. Render との運用差分

- Render は PaaS、OCI VM は IaaS（OS 管理が必要）
- ただしこの構成では `git push -> GitHub Actions -> SSH deploy` なので、運用体験はかなり近づきます
- K8s 相当を使いたくなったら将来 `k3s` へ移行可能です
