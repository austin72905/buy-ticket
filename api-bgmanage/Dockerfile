# syntax=docker/dockerfile:1.7
# 從儲存庫根目錄執行 docker build -f api-bgmanage/Dockerfile -t api-bgmanage:local .

FROM golang:1.25-bookworm AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download
COPY . ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api-bgmanage ./api-bgmanage

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=builder /out/api-bgmanage /app/api-bgmanage
EXPOSE 8082
USER nonroot:nonroot
ENTRYPOINT ["/app/api-bgmanage"]
