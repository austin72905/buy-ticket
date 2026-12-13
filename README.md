# Buy Ticket

高併發搶票系統範例。核心重點是排隊閘門、Redis 庫存、PostgreSQL 交易一致性、付款 callback、idempotency、scheduler 補償與後台管理。

售票 API、後台 API 和背景排程可以各自建置與部署，三者共用同一個 Go module、資料庫 schema 和售票交易邏輯。根目錄也提供可透過 `APP_ROLE` 選擇啟動模式的整合入口。

服務專屬的業務模型放在各自的 `domain/`。活動、庫存、訂單、付款和 outbox 等跨服務共用模型放在 `internal/domain/`。
前台會員與後台管理的 service 實作放在各自的 `service/`。售票交易與排程操作共用 `internal/booking/`，前後台共用的登入 session 放在 `internal/session/`。
會員與 API 冪等鍵的資料存取在售票服務的 `repository/`，管理員、主辦方與稽核紀錄的資料存取在後台服務的 `repository/`。活動、訂單、付款等跨服務的資料存取共用 `internal/repository/`。

## 獨立服務

從 repo 根目錄執行下列指令。可以在不同終端機各啟動一個服務。

| 服務 | 指令 | 服務範圍 |
| --- | --- | --- |
| `api-booking` | `go run ./api-booking` | 前台會員、活動、排隊、保留、訂單和付款，預設 `:8080` |
| `api-bgmanage` | `go run ./api-bgmanage` | `/admin/*`，預設 `:8082` |
| `svc-bg-schedule` | `go run ./svc-bg-schedule` | 放行、逾期清理、庫存與付款對帳、outbox 發送 |

每個服務用自己的 `Dockerfile`。從根目錄執行以下指令，讓 Docker 可以讀到共用程式碼。

```powershell
docker build -f api-booking/Dockerfile -t api-booking:local .
docker build -f api-bgmanage/Dockerfile -t api-bgmanage:local .
docker build -f svc-bg-schedule/Dockerfile -t svc-bg-schedule:local .
```

容器請注入 `APP_POSTGRES_DSN` 和 `APP_REDIS_ADDR`，讓三個服務連到同一套 PostgreSQL 與 Redis。部署前執行一次共用的 migration。獨立後台 API 可用 `APP_ADMIN_SERVER_ADDR` 覆蓋監聽位址。

分開執行 API 時，部署入口可把 `/api/admin/*` 轉給 `api-bgmanage`，其他 `/api/*` 轉給 `api-booking`，並移除 `/api` 前綴。Vite 本機開發可在執行 `npm run dev` 的 PowerShell 設定 `$env:VITE_ADMIN_API_PROXY_TARGET = "http://localhost:8082"`。金流 callback 仍由 `api-booking` 接收。

獨立排程服務部署一個副本。使用它時，整合入口請以 `APP_ROLE=api` 執行，或直接啟動兩個獨立 API，避免重複啟動排程。

## Architecture

```text
Vue Frontend
  -> Go API
      -> PostgreSQL
      -> Redis Queue / Stock / Session
      -> Mock Payment Service

Scheduler Role
  -> PostgreSQL
  -> Redis Queue / Stock
  -> Mock Payment Service
  -> queue promotion
  -> order expiration
  -> event status advance
  -> purchase-token cleanup
  -> queue-timeout cleanup
  -> stock reconciliation
  -> payment reconciliation (enabled by default)
  -> outbox publish (enabled by default)
```

### System Diagram

```mermaid
flowchart LR
  FE["Vue Frontend"] --> API["Go API (APP_ROLE=api)"]
  API --> PG["PostgreSQL"]
  API --> Redis["Redis Queue / Stock / Session"]
  API --> Pay["Mock Payment Service"]

  Scheduler["Go Scheduler (APP_ROLE=scheduler)"] --> PG
  Scheduler --> Redis
  Scheduler --> Pay

  PG --> Outbox["outbox_events"]
  Scheduler --> Outbox
  Scheduler --> Notify["Payment Success Notification (log first)"]
```

### Runtime Roles

| Role | 說明 |
| --- | --- |
| `APP_ROLE=all` | 本機/dev 預設，API + scheduler 都啟動 |
| `APP_ROLE=api` | 只啟動 HTTP API，不跑 background jobs |
| `APP_ROLE=scheduler` | 只跑 background jobs，不啟動 HTTP server |

使用整合 image 的 Kubernetes 部署可透過兩個 Deployment 分工：

```text
buy-ticket-api        APP_ROLE=api
buy-ticket-scheduler  APP_ROLE=scheduler
```

這樣 API replicas 擴充時，不會同時啟動多份 scheduler。

Queue、stock 與 session 在 local、dev 與 prod 都使用 Redis。開發用的 `.env.local` 指向 Docker 內網的 `10.20.0.11:6379`。部署環境由程序環境變數提供 Redis 位址。Memory store 只供單元測試注入。

## Core Features

### Queue

- 使用 Redis queue model：`waiting ZSET` + `ready ZSET`。
- `/queue/join` 只加入 waiting queue。
- scheduler 依 `QUEUE_RELEASE_LIMIT` 定期放行 ready token。
- ready 後產生 `purchase_token`，前端才能 reserve ticket。
- API 有 backpressure，避免瞬間大量 `/queue/join` 打爆服務。

相關文件：

- `doc/queue-design.md`

### Booking Sequence

```mermaid
sequenceDiagram
  participant FE as Vue Frontend
  participant API as Go API
  participant Redis as Redis Queue/Stock
  participant PG as PostgreSQL
  participant Sch as Scheduler

  FE->>API: POST /queue/join
  API->>Redis: ZADD waiting queue
  Sch->>Redis: promote waiting -> ready
  FE->>API: GET /queue/status
  API->>Redis: read ready token + purchase_token
  FE->>API: POST /reservations
  API->>Redis: reserve stock
  API->>PG: create reservation
  FE->>API: POST /orders
  API->>PG: create pending order
```

### Inventory

- Redis 做高併發 reserve 快取。
- PostgreSQL 是 durable consistency boundary。
- 票區庫存有 `reserved_quantity` / `sold_quantity`。
- 訂單逾時會釋放 reservation 與庫存。
- `stock-reconcile` scheduler 會修復 Redis 與 DB 庫存差異。

相關文件：

- `doc/stock-reconciliation.md`

### Payment

付款主流程：

```text
POST /payments/start
-> 建立 payment_attempt
-> 後端呼叫 mock payment service
-> 等 provider callback
-> callback 成功後建立 payment、order PAID、reservation CONFIRMED
```

已包含：

- Payment attempt log。
- Payment-only idempotency。
- Provider callback idempotency。
- 金流請求使用 HTTP 逾時控制，連續失敗時不自動切換供應商。
- 多 provider router，但不自動重送同一筆 attempt 到另一家。
- Payment reconciliation：callback 遺失時，scheduler 主動查 provider payment status。

相關文件：

- `doc/payment-design.md`

### Payment Sequence

```mermaid
sequenceDiagram
  participant FE as Vue Frontend
  participant API as Go API
  participant Pay as Mock Payment Service
  participant PG as PostgreSQL
  participant Sch as Scheduler

  FE->>API: POST /payments/start
  API->>PG: create payment_attempt
  API->>Pay: POST /api/payment/process
  Pay-->>API: callback /payments/provider/ecpay/callback
  API->>PG: payment + order PAID + reservation CONFIRMED
  API->>PG: insert outbox_events PAYMENT_SUCCEEDED
  Sch->>PG: poll pending outbox_events
  Sch->>Sch: log payment success notification
```

### Payment Reconciliation Sequence

```mermaid
sequenceDiagram
  participant API as Go API
  participant Pay as Mock Payment Service
  participant PG as PostgreSQL
  participant Sch as Scheduler

  API->>Pay: POST /api/payment/process
  Pay--xAPI: callback failed after retries
  Sch->>PG: find stale PROCESSING/TIMEOUT attempts
  Sch->>Pay: GET /api/payment/query
  Pay-->>Sch: SUCCESS
  Sch->>PG: complete payment + order PAID
  Sch->>PG: insert outbox_events PAYMENT_SUCCEEDED
```
### Outbox

付款成功後會在同一個 DB transaction 寫入 `outbox_events`：

```text
PAYMENT_SUCCEEDED
```

目前 publisher 先用 log 模擬付款成功通知，不接真 SMTP。未來可以替換成 RabbitMQ / Kafka / Notification Service。

相關文件：

- `doc/payment-design.md`

### Admin Backoffice

後台帳號與前台使用者分離。

- `SUPER_ADMIN`：最高權限，可管理 organizers、admin users、events。
- `EVENT_ADMIN`：主辦方帳號，只能看自己 organizer 的資料。

目前後台支援：

- Admin login/logout/me。
- Organizer list / create / update。
- Admin user list / create / update。
- Event list / get / create / update。
- Section list / create / update。
- Orders keyset pagination。
- Audit logs keyset pagination。
- Sensitive data masking / reveal audit log。
- `events`、`event_sections`、`organizers`、`admin_users` 使用 `version` 做 optimistic lock。

相關文件：

- `doc/admin-backoffice.md`

## Local Development

### 本機基礎設施與應用服務

兩份 Compose 共用外部 Bridge 網路 `buy-ticket-lan`。`make infra-up` 和 `make up` 都會在網路不存在時建立它。直接使用 Compose 時，先執行 `make lan`。

```powershell
make infra-up
```

這會啟動 PostgreSQL（`10.20.0.10:5432`）和 Redis（`10.20.0.11:6379`）並等待兩者就緒。

執行 migration：

```powershell
make migrate-up
```

使用 Compose 建置並啟動前台 API（8080）、後台 API（8082）與背景排程。

```powershell
docker compose up -d --build
```

`docker compose down` 只停止應用服務。需要停止基礎設施時，另執行 `docker compose -f docker-compose.infra.yml down`。兩組服務各自管理，資料卷會保留。

應用容器透過 `.env.local` 連線至內網的 PostgreSQL、Redis 和主機上的模擬金流。兩個 API 發佈至主機所有介面，請留意防火牆設定。資料庫和 Redis 的主機連接埠僅綁定 `127.0.0.1`。

若在 Windows 主機直接執行 Go 服務，先[覆蓋容器專用位址](doc/deployment-startup.md)，並避免與 Compose 同時啟動相同的 API 或排程。

```powershell
make run-dev
```

或指定 role：

```powershell
$env:APP_ROLE="api"
go run .
```

```powershell
$env:APP_ROLE="scheduler"
go run .
```

### Mock Payment Service

Mock payment service 是外部相依服務，不在這個 repository，也不會由本專案的 `docker compose up -d` 啟動。啟動 Go API 的付款流程前，需先另行啟動一個相容的 mock payment service。後端預設連線位址為：

```text
http://localhost:8081
```

健康檢查：

```powershell
curl http://localhost:8081/health
```

Payment reconciliation 與 outbox publish 預設啟用，可分別透過 `PAYMENT_RECONCILE_ENABLED` 與 `OUTBOX_PUBLISH_ENABLED` 關閉。

## Testing

後端測試：

```powershell
go test ./...
```

Swagger 重新生成：

```powershell
swag init -g main.go -o docs
```

如果尚未安裝 `swag`：

```powershell
go install github.com/swaggo/swag/cmd/swag@latest
```

## K6 Flow

高併發壓測前，先準備固定測試使用者與 session。

註冊測試使用者：

```powershell
k6 run -e BASE_URL=http://localhost:8080 -e USER_COUNT=1000 -e REGISTER_VUS=50 tests/k6/register-users.js
```

產生 session 檔：

```powershell
$env:BASE_URL="http://localhost:8080"
$env:USER_COUNT="1000"
$env:LOGIN_CONCURRENCY="50"
go run ./cmd/k6-login-sessions
```

執行搶票 flow：

```powershell
k6 run -e BASE_URL=http://localhost:8080 -e EVENT_ID=1 -e QUANTITY=1 -e VUS=1000 -e MAX_QUEUE_POLLS=120 tests/k6/booking-flow.js
```

主要壓測流程：

```text
healthz
讀取 event / availability
使用預先登入 session
join queue
poll queue status
reserve ticket
create order
```

## Demo Flow

建議展示順序：

```text
1. 開啟 API、scheduler、Redis、PostgreSQL、mock payment service
2. 前台登入
3. 進入活動頁
4. 加入排隊
5. ready 後選票並建立 reservation
6. 確認訂單
7. POST /payments/start
8. mock payment callback 成功
9. order 變 PAID
10. reservation 變 CONFIRMED
11. outbox_events 產生 PAYMENT_SUCCEEDED
12. scheduler 發布 outbox log
```

## Deployment

實際部署使用獨立 repository 管理的 Helm chart：

- [austin72905/buy-ticket-deploy](https://github.com/austin72905/buy-ticket-deploy)

Chart 位於 `buy-ticket-deploy` repository 根目錄，主要設定檔為 `values.yaml`。取得 deployment repository 後，可在其根目錄檢查渲染結果：

```powershell
helm template buy-ticket . -f ./values.yaml
```

本 repository 內的 `charts/buy-ticket` 不是目前實際部署使用的 chart；部署設定與環境變更應以 `buy-ticket-deploy` repository 為準。

正式部署時建議：

```text
API replicas: 2+
Scheduler replicas: 1
PostgreSQL / Redis 作為外部 infra
```
