# Typed Config 設定說明

## 設計方向

各服務的 `main.go` 直接呼叫自己的 `conf.ConfigBuilder()`，讀取該服務內嵌的 `conf/default.yaml` 和環境變數。Viper 的覆蓋規則由 `internal/conf` 提供。根目錄的整合入口使用 `internal/conf/default.yaml`。

設定優先順序（由高到低）：

1. 程序的環境變數，例如 `APP_REDIS_ADDR`。
2. 目前工作目錄的 `.env.local`。如果已有 `.env`，優先讀取 `.env`。只在 `APP_ENV` 未設定、`local` 或 `dev` 時讀取這些檔案。
3. 各執行入口內嵌的 `default.yaml`。

現有 Helm 部署的 `REDIS_ADDR` 等名稱仍可使用。同一來源同時提供新舊名稱時，`APP_` 開頭的名稱優先。Stage 和 production 可透過 Deployment env、ConfigMap 與 Secret 注入設定。

## 本機啟動

從專案根目錄啟動時，會自動讀取 `.env.local`。個人的覆蓋設定可放在 Git 忽略的 `.env`。

```powershell
make run-dev
```

`make run-dev` 會設定 `APP_ENV=dev`。專案提供的 `.env.local` 包含以下本機設定：

- `APP_REDIS_ADDR=localhost:6379`
- `APP_ORDER_PAYMENT_TTL_MINUTES=3`
- mock payment 簽章設定使用測試值

Queue、stock 與 session 都使用 Redis。本機的 `localhost:6379` 由 `.env.local` 提供。沒有本機環境檔時，需要透過程序環境變數設定 `APP_REDIS_ADDR`。Memory store 僅保留給單元測試直接注入。

## Runtime Role

獨立入口 `api-booking`、`api-bgmanage` 和 `svc-bg-schedule` 各自啟動對應的功能。下列 `APP_ROLE` 模式供根目錄的整合入口使用。

`APP_ROLE` 控制同一個 binary 的啟動模式：

| APP_ROLE | 行為 |
| --- | --- |
| `all` 或未設定 | API + scheduler，適合本機開發 |
| `api` | 只啟動 HTTP API |
| `scheduler` | 只啟動背景排程，不 listen HTTP port |

既有 Kubernetes 部署使用同一個整合 image，透過兩個 Deployment 分工：

- API Deployment：`APP_ROLE=api`
- Scheduler Deployment：`APP_ROLE=scheduler`

Scheduler job 目前有本地 no-overlap guard：

- 同一個 scheduler Pod 內，同一個 job 如果上一輪還沒跑完，下一輪會直接跳過。
- 這可以避免每秒或短週期 job 在單一 process 內重入。
- 這不是 Redis distributed lock；如果 scheduler replicas 大於 1，不同 Pod 之間仍可能同時執行同一個 job。
- 目前 Kubernetes 建議維持 `scheduler.replicaCount=1`。若未來要 scheduler HA，再補 Redis lock 或 leader election。

## 主要環境變數

| 變數 | 說明 |
| --- | --- |
| `APP_SERVER_ADDR` | HTTP listen address，例如 `:8080` |
| `APP_ADMIN_SERVER_ADDR` | 獨立後台 API 的監聽位址，預設 `:8082` |
| `APP_PPROF_ENABLED` | 是否開啟 `/debug/pprof` |
| `APP_QUEUE_RELEASE_LIMIT` | 每次 scheduler 放行到 ready 的人數上限 |
| `APP_QUEUE_JOIN_MAX_IN_FLIGHT` | 單一 API process 內 `/queue/join` 最大同時處理數 |
| `APP_ORDER_PAYMENT_TTL_MINUTES` | 訂單待付款時間 |
| `APP_SESSION_TTL_HOURS` | 前台 / 後台 session TTL |
| `APP_POSTGRES_DSN` | PostgreSQL 連線字串 |
| `APP_REDIS_ADDR` | Redis 位址，必填。本機 `.env.local` 設為 `localhost:6379` |
| `APP_PAYMENT_MOCK_BASE_URL` | mock payment primary provider URL |
| `APP_PAYMENT_MOCK_BACKUP_BASE_URL` | mock payment backup provider URL |
| `APP_PAYMENT_MOCK_CALLBACK_URL` | mock payment callback 回打 buy-ticket 的 URL |
| `APP_PAYMENT_BREAKER_*` | payment provider circuit breaker 設定 |
| `APP_PAYMENT_RECONCILE_*` | payment attempt 補償查詢排程設定；`APP_PAYMENT_RECONCILE_WORKERS` 預設為 5 |
| `APP_OUTBOX_PUBLISH_*` | outbox 發送排程設定 |

完整範例請看 `.env.local`。

## 驗證規則

根目錄的整合入口會驗證 `APP_ROLE`。所有入口都會驗證自身的設定型別和資料庫位址。

售票 API 驗證 `APP_SERVER_ADDR`，後台 API 驗證 `APP_ADMIN_SERVER_ADDR`。排程只需要資料庫連線設定。
