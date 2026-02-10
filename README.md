## Rate Limiter Service (Doitpay Take Home)

A Go HTTP service with a **Redis‑backed, distributed rate limiter**.  
It demonstrates multiple rate‑limiting algorithms (fixed window, token bucket, hybrid), per‑client configuration, and integration as Gin middleware.

---

## Features

- **Multiple algorithms**: fixed window, token bucket, and a Redis‑Lua hybrid (token bucket + fixed window).
- **Distributed & thread‑safe**: all counters stored in Redis with atomic operations.
- **Per‑client configuration**:
  - Static defaults from environment.
  - Dynamic per‑client overrides stored in Redis via `/api/v1/config` endpoints.
- **HTTP middleware**:
  - Plugs into Gin as a global middleware on `/api/v1/*`.
  - Identifier can come from IP / API key / custom extractors.
- **Rich tests**:
  - `miniredis` + `clock.Mock` for deterministic tests.
  - Concurrency and edge‑case coverage for limiter, middleware, and config flows.

---

## Architecture (high level)

- `cmd/api/main.go` – application entrypoint.
- `config/`  
  - `viper.go` – configuration loader (.env + env vars).  
  - `gin.go` – Gin engine, CORS, error handler.  
  - `redis.go` – Redis client setup.  
  - `app.go` – wiring (Bootstrap): limiter, middleware, repositories, usecases, handlers, routes.
- `app/api/rate_limiter/` – **core rate limiting package**:
  - `types.go` – `RateLimiter` interface, `Config`, `Result`.
  - `fixed_window.go` / `*_test.go` – fixed window implementation.
  - `token_bucket.go` / `*_test.go` – token bucket implementation.
  - `hybird.go` / `*_test.go` – hybrid (Redis Lua: token bucket + fixed window).
  - `limiter.go` – `NewRateLimiter` selector and `RedisConfigProvider`.
  - `rate_limit.go` – load default `Config` from env.
- `app/api/middleware/` – Gin middleware that calls `RateLimiter`.
- `internal/`  
  - `entity`, `model`, `repository`, `usecase`, `handler` – clean‑architecture layers for:
    - product CRUD (demo data),
    - rate limit configuration CRUD (per client) using Redis JSON storage.
- `docker-compose.yaml` – Redis + app container (for easy local run).

---

## Rate limiting algorithms

All algorithms implement:

```go
type RateLimiter interface {
    Allow(ctx context.Context, identifier string, cfg Config) (Result, error)
    AllowN(ctx context.Context, identifier string, n int, cfg Config) (Result, error)
    Reset(ctx context.Context, identifier string, cfg Config) error
}
```

`Config` and `Result`:

```go
type Config struct {
    Limit  int           // max requests per window
    Burst  int           // extra burst capacity
    Window time.Duration // window size
    Prefix string        // Redis key prefix
}

type Result struct {
    Allowed    bool
    Limit      int
    Remaining  int
    RetryAfter time.Duration
    ResetAt    time.Time
}
```

### 1. Fixed Window (`FixedWindowLimiter`)

**File**: `app/api/rate_limiter/fixed_window.go`

- Uses Redis `INCRBY` per `(identifier, window)` and `EXPIRENX` to expire counters.
- Window key format (default prefix `"ratelimit"`):
  - `ratelimit:fixed:{identifier}:{window_unix}`.
- Max allowed per window: `Limit + Burst`.

**Pros**:
- Very simple and fast.
- Easy to reason about.

**Cons**:
- Classical fixed‑window edge: burst at boundary (e.g. at t=59s and t=61s).

### 2. Token Bucket (`TokenBucketLimiter`)

**File**: `app/api/rate_limiter/token_bucket.go`

- Stores state per identifier in Redis hash:
  - `ratelimit:bucket:{identifier}` → `{ tokens, last_refill }`.
- Uses integer math with milli‑precision to avoid float drift:
  - Capacity = `Limit + Burst`.
  - Smooth refill proportional to elapsed time.
- Supports `AllowN` and returns `RetryAfter` when denied.

**Strengths**:
- Smooth rate‑limiting, good for handling bursts.
- Precise `RetryAfter` based on token deficit.

**Note**:
- Updates are done via `HGETALL` + `TxPipeline(HSET+EXPIRE)`; safe for practical use but not mathematically strict under extreme contention.  
  The **hybrid limiter** below adds a fully atomic variant.

### 3. Hybrid (`HybridLimiter`) – Fixed Window + Token Bucket (Redis Lua)

**File**: `app/api/rate_limiter/hybird.go`

- Uses a single Lua script executed in Redis:
  - `bucketKey = {prefix}:bucket:{identifier}`
  - `windowKey = {prefix}:window:{identifier}`
- Script logic:
  1. Reconstruct token bucket (tokens, last_refill).
  2. Refill tokens based on elapsed time and rate.
  3. If not enough tokens for requested `n` → deny and return TTL.
  4. Atomically increment fixed window counter (`INCR windowKey` with TTL).
  5. If window limit exceeded → revert increment (`DECR`) and deny.
  6. On success: deduct tokens, set updated state, return `Allowed`, `Remaining`, and TTL.

**Why this is good**:
- All decisions are **atomic** on Redis (no race between concurrent requests).
- Enforces both:
  - Average rate (token bucket),
  - Hard per‑window cap (fixed window).

---

## How configuration works

### Default configuration (from env)

Loaded in `LoadDefaultConfigFromEnv` and used in `config.Bootstrap`:

- `REQUESTS_PER_WINDOW` – default `Limit` (int).
- `BURST_SIZE` – default `Burst` (int).
- `WINDOW_SIZE_SECONDS` – default `Window` in seconds (int).
- `RATE_LIMIT_PREFIX` – Redis key prefix, default `"ratelimit"`.
- `RATE_LIMIT_ALGORITHM` – `"token_bucket"`, `"fixed_window"`, or `"hybrid"`.

These become the **fallback config** when a client does not have a custom config in Redis.

### Per‑client config in Redis

There are two layers of config:

1. **Runtime config for the limiter** (`RedisConfigProvider`, used by middleware):

   - Key: `{Prefix}:config:{identifier}`, e.g. `ratelimit:config:user1`.
   - Hash fields:
     - `limit`  – int
     - `burst`  – int
     - `window` – int seconds
   - If no key exists, `RedisConfigProvider` returns the default `Config` (including `Prefix`).

2. **Rate limit config CRUD API** (for admin / management):

   - `internal/entity.RateLimitConfig` and `RedisRateLimitConfigRepository` store JSON configs under:
     - `ratelimit:config:{clientID}` as well (same logical namespace).
   - `RateLimitConfigUsecase` and `RateLimitConfigHandler` expose REST endpoints under `/api/v1/config`.

> Important: we aligned the **prefix** so both layers use the same `RATE_LIMIT_PREFIX` (default `"ratelimit"`), so the middleware and the CRUD endpoints see consistent data.

---

## Running the service

### 1. Prerequisites

- Go **1.21+** (module uses latest Go toolchain).
- Redis instance (local or via Docker).

### 2. Environment variables

Create a `.env` in the project root or export env vars manually. Main variables:

- **App / server**
  - `WEB_PORT` – HTTP port (default `8080` if zero).
- **Redis**
  - `REDIS_ADDR` – e.g. `localhost:6379`.
  - `REDIS_PASSWORD` – optional.
- **Rate limiting defaults**
  - `RATE_LIMIT_ALGORITHM` – `token_bucket`, `fixed_window`, or `hybrid` (default: `hybrid` in code path).
  - `REQUESTS_PER_WINDOW` – e.g. `10`.
  - `WINDOW_SIZE_SECONDS` – e.g. `60`.
  - `BURST_SIZE` – e.g. `5`.
  - `RATE_LIMIT_PREFIX` – e.g. `ratelimit`.

### 3. Start Redis

Using Docker:

```bash
docker compose up redis
```

or any other local Redis.

### 4. Run the API server

From project root:

```bash
go mod tidy
go run ./cmd/api
```

Server listens on `:WEB_PORT` (or `:8080`).

---

## HTTP API & how to access the rate‑limited endpoints

All routes are registered under `RouteConfig.RegisterRoutes` and share the rate‑limit middleware:

- Base path: `/api/v1`.
- Middleware: `RateLimitMiddleware` is applied **once** on the group:

  ```go
  router := c.App.Group("/api/v1")
  router.Use(c.RateLimiterMW.Middleware())
  ```

### Identifier (who is rate limited?)

In `middleware.Middleware`:

- `identifier := extractor(c)`
- Default `extractor` is `ExtractByIP`:
  - `ClientIP()` or `X-Forwarded-For` / `X-Real-IP` inside Gin.
- Other helpers:
  - `ExtractByAPIKey` – reads `Authorization: Bearer <token>` or `X-API-Key`.
  - `ExtractByUserID` – uses `c.Get("userID")`.
  - `CombinedExtractor(...)` – tries multiple strategies.

You can easily swap the extractor in `config.Bootstrap`:

```go
rateLimitMiddleware := middleware.NewRateLimitMiddleware(
    limiter,
    configProvider,
    middleware.ExtractByAPIKey, // or CombinedExtractor(...)
    cfg.Log,
)
```

### Product endpoints (rate‑limited)

Under `/api/v1` and **guarded by the middleware**:

- `POST   /api/v1/product`
- `GET    /api/v1/product/:id`
- `PUT    /api/v1/product/:id`
- `DELETE /api/v1/product/:id`
- `GET    /api/v1/product`

Each request will:

1. Extract `identifier` (IP or API key).
2. Load config via `RedisConfigProvider`:
   - Per‑client config if exists,
   - Else default config from env.
3. Call `RateLimiter.Allow(...)` and:
   - If allowed → request continues to handler.
   - If denied → returns `429` with:
     - `X-RateLimit-Limit`
     - `X-RateLimit-Remaining`
     - `X-RateLimit-Reset`
     - `Retry-After`

### Rate limit configuration endpoints

CRUD over client config (backed by Redis JSON) under `/api/v1`:

- `POST   /api/v1/config`  
  Create a config:

  ```json
  {
    "client_id": "user1",
    "max_requests": 100,
    "window_seconds": 60,
    "burst": 10,
    "description": "VIP client"
  }
  ```

- `PUT    /api/v1/config/:client_id` – partial update.
- `GET    /api/v1/config/:client_id` – get a single config.
- `GET    /api/v1/config` – list all configs.
- `DELETE /api/v1/config/:client_id` – delete config.

These endpoints are implemented via:

- `RateLimitConfigHandler` (`internal/handler/rate_limit_handler.go`),
- `RateLimitConfigUsecase`,
- `RedisRateLimitConfigRepository`.

They allow you (or an admin panel) to manage per‑client limits at runtime.

---

## Testing

Run all tests:

```bash
go test ./...
```

Key test areas:

- `app/api/rate_limiter/fixed_window_test.go`
- `app/api/rate_limiter/token_bucket_test.go`
- `app/api/rate_limiter/hybird_test.go`
- `app/api/middleware/middleware_test.go`
- `internal/.../*_test.go` for handlers, usecases, repositories.

Tests use:

- `miniredis` – in‑memory Redis.
- `clock.Mock` – deterministic time for token bucket.
- Various concurrent scenarios to validate behavior under load.

### Load testing with k6

To validate the rate limiter behavior under load, you can use [k6](https://k6.io/) and the provided script:

- Script: `test/k6_rate_limit.js`

Example usage:

```bash
# Install k6 (see official docs)
# https://k6.io/docs/

# Run against local server with a specific client key
k6 run test/k6_rate_limit.js \
  --env BASE_URL=http://localhost:8080 \
  --env CLIENT_KEY=user1
```

Recommended flow:

1. Create a per‑client config:

   ```bash
   curl -X POST http://localhost:8080/api/v1/config \
     -H "Content-Type: application/json" \
     -d '{
       "client_id": "user1",
       "max_requests": 50,
       "window_seconds": 60,
       "burst": 10,
       "description": "k6 test client"
     }'
   ```

2. Run the k6 script with `CLIENT_KEY=user1`.  
   Under load you should observe a mix of `200 OK` and `429 Too Many Requests`, and headers:
   - `X-RateLimit-Limit` ≈ `max_requests + burst`
   - `X-RateLimit-Remaining`
   - `X-RateLimit-Reset`
   - `Retry-After` (on 429).

For scenario design and open‑model load patterns, see Grafana k6 docs on the [`ramping-arrival-rate` executor](https://k6.io/docs/using-k6/scenarios/executors/ramping-arrival-rate/).

---

## Design decisions & limitations

- **Redis as a distributed store**:
  - Makes rate limits consistent across multiple instances of this service.
  - Lua in `HybridLimiter` guarantees atomicity for strict scenarios.
- **Config separation**:
  - Simple `Config`/`Result` for algorithms (pure logic).
  - `RedisConfigProvider` & `LoadDefaultConfigFromEnv` bridge env/Redis to the limiter.
- **Limitations**:
  - Token bucket implementation alone is not strictly atomic under extreme contention; for strict guarantees, use the **hybrid** algorithm.
  - Service does not persist product data beyond Redis (no SQL DB – by design for this task).

---

## How I would extend this with more time

- Add observability: Prometheus metrics for rate limit hits/misses.
- Add admin/authentication around `/api/v1/config` endpoints.
- Extend per‑endpoint limits (e.g. limit per `identifier + route`).
- Add a `/health` and `/metrics` endpoint outside the rate‑limited group.

---

## References and further reading

- **Conceptual overview of rate limiting and its use cases** – [Cloudflare Learning Center: What is rate limiting?](https://www.cloudflare.com/learning/bots/what-is-rate-limiting/)  
- **Open‑model load patterns and arrival‑rate executors in k6** – [Grafana k6 documentation: ramping-arrival-rate](https://k6.io/docs/using-k6/scenarios/executors/ramping-arrival-rate/)  
- **Token bucket and fixed window algorithms** – widely described in networking and API gateway literature (e.g., RFCs and standard QoS texts); this implementation follows the common formulations used in many production API gateways (average rate enforced by token bucket, hard cap by fixed window) combined via Redis and Lua for atomicity.

