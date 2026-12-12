# syntax=docker/dockerfile:1.7
# 從儲存庫根目錄執行 docker build -f svc-bg-schedule/Dockerfile -t svc-bg-schedule:local .

FROM golang:1.25-bookworm AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download
COPY . ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/svc-bg-schedule ./svc-bg-schedule

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=builder /out/svc-bg-schedule /app/svc-bg-schedule
USER nonroot:nonroot
ENTRYPOINT ["/app/svc-bg-schedule"]
