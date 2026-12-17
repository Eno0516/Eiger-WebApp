# ビルドコンテキストは、リポジトリのルート(go.work と miniapps/ を含めるため)。
#   docker build -f backend/Dockerfile .
# Go の版は backend/go.mod の go ディレクティブと合わせること
FROM golang:1.25-alpine AS builder

WORKDIR /src

# 依存のダウンロードは、go.mod / go.sum が変わらない限り、キャッシュを使う。
# ミニアプリを足したら、go.work の use と、ここの COPY を1行ずつ足す。
COPY go.work go.work.sum ./
COPY backend/go.mod backend/go.sum backend/
COPY miniapps/car/backend/go.mod miniapps/car/backend/go.sum miniapps/car/backend/
COPY miniapps/event/backend/go.mod miniapps/event/backend/go.sum miniapps/event/backend/
RUN go mod download

COPY backend/ backend/
COPY miniapps/ miniapps/
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/server ./backend/cmd/server

FROM scratch

COPY --from=builder /out/server /server
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

EXPOSE 8080

ENTRYPOINT ["/server"]
