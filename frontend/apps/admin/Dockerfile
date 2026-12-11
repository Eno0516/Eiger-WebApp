# ビルドコンテキストは、リポジトリのルート(npm workspaces のルートがここにあるため)。
#   docker build -f frontend/apps/admin/Dockerfile .
FROM node:20-alpine AS builder

WORKDIR /app

# workspace のルートと、全ワークスペースの package.json が揃っていないと npm ci は整合性を検証できない。
# 本体の共有パッケージと、ミニアプリの frontend は、まとめてコピーする。
COPY package.json package-lock.json ./
COPY frontend/packages/ frontend/packages/
COPY frontend/gen/ frontend/gen/
COPY frontend/apps/ frontend/apps/
COPY miniapps/ miniapps/

RUN npm ci --workspace=@eiger/admin --include-workspace-root
RUN npm run build --workspace=@eiger/admin

FROM nginx:alpine

COPY --from=builder /app/frontend/apps/admin/dist /usr/share/nginx/html
COPY frontend/apps/admin/nginx.conf /etc/nginx/conf.d/default.conf

EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]
