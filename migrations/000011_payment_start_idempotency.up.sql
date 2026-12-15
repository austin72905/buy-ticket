-- 舊版未保存原始 HTTP 回應，改用現有交易狀態重建回應，避免重送時再次呼叫金流。
WITH history AS (
    SELECT a.*, o.user_id,
           count(*) OVER (PARTITION BY o.user_id, a.idempotency_key) AS uses,
           row_number() OVER (PARTITION BY o.user_id, a.idempotency_key ORDER BY a.id) AS seq
    FROM payment_attempts a
    JOIN orders o ON o.id = a.order_id
    WHERE a.idempotency_key IS NOT NULL AND a.idempotency_key <> ''
)
INSERT INTO idempotency_keys (
    user_id, endpoint, key, request_hash, status, response_status, response_body,
    expires_at, created_at, updated_at
)
SELECT user_id, 'POST /payments/start', idempotency_key,
       -- 同一會員跨訂單重用的舊鍵無法唯一對應，保留衝突標記讓所有重送回傳 409。
       CASE WHEN uses > 1 OR request_payload IS NULL THEN 'legacy-conflict'
            ELSE encode(sha256(convert_to(
                '{"order_id":' || order_id::text || ',"method":' || to_json(method)::text ||
                CASE WHEN coalesce(request_payload->>'provider', '') = '' THEN ''
                     ELSE ',"provider":' || to_json(request_payload->>'provider')::text END || '}',
                'UTF8')), 'hex')
       END,
       2, 202,
       jsonb_strip_nulls(jsonb_build_object(
           'id', id, 'order_id', order_id, 'idempotency_key', idempotency_key,
           'provider', provider, 'merchant_trade_no', merchant_trade_no,
           'provider_trade_no', provider_trade_no, 'method', method, 'amount', amount,
           'status', CASE status WHEN 1 THEN 'PROCESSING' WHEN 2 THEN 'SUCCEEDED'
                       WHEN 3 THEN 'FAILED' WHEN 4 THEN 'TIMEOUT' WHEN 5 THEN 'CANCELLED' END,
           'expires_at', expires_at, 'succeeded_at', succeeded_at, 'failed_at', failed_at,
           'created_at', created_at, 'updated_at', updated_at
       )),
       greatest(created_at, now()) + interval '24 hours', created_at, updated_at
FROM history
WHERE seq = 1
ON CONFLICT (user_id, key, endpoint) DO NOTHING;

DROP INDEX idx_payment_attempts_order_id_idempotency_key;
