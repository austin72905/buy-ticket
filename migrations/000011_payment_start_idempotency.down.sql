-- 保留已記錄的 API 回應，避免再次升級時遺失冪等紀錄。
CREATE UNIQUE INDEX idx_payment_attempts_order_id_idempotency_key
ON payment_attempts (order_id, idempotency_key)
WHERE idempotency_key IS NOT NULL;
