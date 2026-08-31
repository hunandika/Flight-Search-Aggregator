# BookCabin Flight Search

Go API that aggregates mock airline search results, normalizes them into one flight shape, then filters, caches, and sorts (BookCabin take-home).

## Stack

- **HTTP:** [go-chi/chi](https://github.com/go-chi/chi)
- **Config:** [envconfig](https://github.com/kelseyhightower/envconfig) (`SERVICE_` prefix)
- **Logging:** [zap](https://github.com/uber-go/zap)
- **Rate limit:** [golang.org/x/time/rate](https://pkg.go.dev/golang.org/x/time/rate) (per-provider token bucket)
- **Mock data:** embedded JSON via `go:embed` (no real HTTP, no database)
- **Cache:** in-memory TTL map (`module/search/internal/repository`)



## Quick start

Requires Go **1.26+**:

```bash
cp .env.example .env
make run               # or: go run ./cmd/api
```

- API: [http://localhost:8080](http://localhost:8080) (`GET /health`)
- Search: `POST /api/v1/flights/search`

```bash
# One-way
curl -X POST http://localhost:8080/api/v1/flights/search \
  -H "Content-Type: application/json" \
  -d '{"origin":"CGK","destination":"DPS","departure_date":"2025-12-15"}'

# Round-trip
curl -X POST http://localhost:8080/api/v1/flights/search \
  -H "Content-Type: application/json" \
  -d '{"origin":"CGK","destination":"DPS","departure_date":"2025-12-15","return_date":"2025-12-20"}'
```



## Tests

```bash
make test # or: go test ./...
```



## Makefile


| Target       | What it does                     |
| ------------ | -------------------------------- |
| `make run`   | Run the API (`go run ./cmd/api`) |
| `make build` | Build binary to `bin/api`        |
| `make tidy`  | `go mod tidy`                    |
| `make test`  | Run all tests (`go test ./...`)  |




## Environment variables

Prefix: `SERVICE_`. Defaults match `[.env.example](.env.example)`.


| Variable    | Purpose          | Default |
| ----------- | ---------------- | ------- |
| `HTTP_PORT` | HTTP listen port | `8080`  |
| `LOG_LEVEL` | zap level        | `info`  |




## API overview


| Method | Path                     | Notes                                             |
| ------ | ------------------------ | ------------------------------------------------- |
| `GET`  | `/health`                | Envelope `{ "data": { "status": "ok" } }`         |
| `POST` | `/api/v1/flights/search` | Flat JSON (snake_case); **not** wrapped in `data` |


Request/response use **snake_case** (PDF sample uses camelCase — intentional for this repo).

### `POST /api/v1/flights/search`



#### Request body


| Field            | Required | Description                                                |
| ---------------- | -------- | ---------------------------------------------------------- |
| `origin`         | yes      | IATA origin (e.g. `CGK`)                                   |
| `destination`    | yes      | IATA destination (e.g. `DPS`)                              |
| `departure_date` | yes      | `YYYY-MM-DD`                                               |
| `return_date`    | no       | Round-trip return date; must be ≥ `departure_date`         |
| `passengers`     | no       | Default `1`; filters flights with enough `available_seats` |
| `cabin_class`    | no       | Default `economy`                                          |
| `filters`        | no       | See below                                                  |
| `sort_by`        | no       | Default `best_value`                                       |


**Filters** (all optional):


| Field                                  | Description                            |
| -------------------------------------- | -------------------------------------- |
| `min_price` / `max_price`              | Price range (IDR)                      |
| `max_stops`                            | Max stops (`0` = direct only)          |
| `airlines`                             | Airline IATA codes, e.g. `["GA","QZ"]` |
| `departure_after` / `departure_before` | Local clock `HH:MM`                    |
| `arrival_after` / `arrival_before`     | Local clock `HH:MM`                    |
| `max_duration`                         | Max duration in minutes                |


**Sort values:** `best_value`, `price_asc`, `price_desc`, `duration_asc`, `duration_desc`, `departure_asc`, `arrival_asc`.

#### Response shape

PDF sample uses a flat `flights: []`. This repo implements **bonus round-trip**, so results are split by direction:


| Mode       | Response                                                          |
| ---------- | ----------------------------------------------------------------- |
| One-way    | `outbound_flights[]` populated, `return_flights: []`              |
| Round-trip | `outbound_flights[]` + `return_flights[]` (two parallel searches) |


Each item in those arrays is the same unified `Flight` object (id, airline, departure/arrival, duration, price, …).

Top-level fields:

```json
{
  "search_criteria": { "origin": "CGK", "destination": "DPS", "departure_date": "2025-12-15", "return_date": "2025-12-20", ... },
  "metadata": {
    "total_results": 20,
    "providers_queried": 8,
    "providers_succeeded": 8,
    "providers_failed": 0,
    "search_time_ms": 412,
    "cache_hit": false
  },
  "outbound_flights": [ /* CGK → DPS on departure_date */ ],
  "return_flights": [ /* DPS → CGK on return_date */ ]
}
```

`metadata.cache_hit` is `true` when every direction was served from cache (both directions on round-trip).

#### Best-value scoring

When `sort_by` is `best_value` (default), lower score ranks higher:

```
score = price.amount + (stops × 200_000) + (duration.total_minutes × 5_000)
```

Tie-break: lower price, then shorter duration.

## Mock providers

Simulated in `module/search/internal/client/{garuda,lionair,batikair,airasia}/`. Each reads embedded JSON from `mockdata/`, applies route/date matching, then normalizes.


| Provider         | Delay     | Failure             |
| ---------------- | --------- | ------------------- |
| Garuda Indonesia | 50–100ms  | never               |
| Lion Air         | 100–200ms | never               |
| Batik Air        | 200–400ms | never               |
| AirAsia          | 50–150ms  | ~10% random failure |


Mock JSON includes outbound (CGK→DPS, `2025-12-15`) and return (DPS→CGK, `2025-12-20`) flights in the **same file** per airline; `MatchesCriteria` picks the right rows.

Providers are queried **in parallel** with a **500ms per-provider timeout**. Partial failure is OK — successful providers still contribute flights.

## Architecture & technical decisions

This section explains **why** the project is structured the way it is — not only where files live.

### High-level layout


| Bucket       | Path             | One-sentence job                                            |
| ------------ | ---------------- | ----------------------------------------------------------- |
| App entry    | `cmd/api/`       | Load env, wire search module, listen HTTP                   |
| Shared tools | `internal/`      | Router, middleware, JSON helpers, config                    |
| Domain       | `module/search/` | Flight search: entities, providers, cache, usecase, handler |


Inside `module/search/`:

```
module/search/
├── config/              ← DI wiring (providers → retry → aggregator → cache → handler)
├── entity/              ← SearchRequest, Flight, filters, sort constants
├── util/                ← ParseDateTime, ValidFlight, FilterFlights, SortFlights, FormatIDR
└── internal/            ← private; main.go cannot import these
    ├── handler/         ← POST /search, validation
    ├── usecase/         ← orchestration, round-trip parallel search
    ├── client/          ← mock airline adapters + retry + rate limit
    │   ├── garuda/ lionair/ batikair/ airasia/
    │   ├── retry/
    │   ├── ratelimit/
    │   └── mockdata/    ← embedded JSON
    └── repository/      ← in-memory search cache, airport lookup data
```

**Who talks to whom?**

```
main.go
  → module/search/config.New(log)     # wires everything
  → internal/server                     # mounts /health + /api/v1/flights/*

handler → usecase → cache / aggregator → retry → airline client → mock JSON
```



### Layering inside the search module


| Layer          | Does                                                               | Does not                                        |
| -------------- | ------------------------------------------------------------------ | ----------------------------------------------- |
| **handler**    | Decode JSON, validate input, map errors → HTTP status              | Business rules or provider calls                |
| **usecase**    | Cache lookup, parallel aggregation, filter, sort, round-trip merge | Know Chi / HTTP details                         |
| **client**     | Simulate provider latency, rate limit, load mock JSON, normalize   | Orchestrate multi-provider fan-out              |
| **repository** | TTL cache keyed by search direction                                | Filter/sort (runs after cache on every request) |




### Provider call stack

Each airline client is wrapped before aggregation:

```
aggregator (500ms ctx per provider)
  → retry (max 3 attempts, 20ms / 40ms backoff on ErrProviderUnavailable)
    → airline client (rate limit Wait → random delay → read mock JSON → normalize)
```


| Concern          | Where                     | Notes                                                            |
| ---------------- | ------------------------- | ---------------------------------------------------------------- |
| Parallel fan-out | `usecase/aggregator.go`   | One goroutine per provider; merge successes                      |
| Timeout          | aggregator                | 500ms per provider; failure counted in metadata                  |
| Retry            | `client/retry`            | Only AirAsia-style transient errors                              |
| Rate limit       | inside each client        | Garuda 10/s burst 5; Lion/Batik 8/s burst 4; AirAsia 5/s burst 3 |
| Normalize        | each `client/*/client.go` | Different JSON per airline → unified `entity.Flight`             |
| Validate         | `util.ValidFlight`        | Drop invalid rows; search still returns 200                      |




### Round-trip search

When `return_date` is set:

1. **Outbound:** `OutboundCriteria()` — same origin, destination, and `departure_date`; `return_date` is omitted from the cache key
2. **Return:** `ReturnCriteria()` — origin and destination are reversed (e.g. DPS→CGK if outbound was CGK→DPS), and `return_date` is used as the departure date
3. Both directions run **in parallel** (`sync.WaitGroup`), each through the same cache → aggregate → filter → sort path
4. Metadata sums provider stats across directions; `cache_hit` requires both directions to hit



### Caching

- In-memory TTL: **60s** (`usecase.CacheTTL`), wired in `module/search/config/http.go`
- Key: `origin|destination|departure_date|passengers|cabin_class` (no `return_date` — the return trip gets its own key because origin/destination are reversed and the date is the return date)
- Filter and sort always run on every request (not cached)
- All-failed aggregations are **not** cached



### Normalization & inconsistencies


| Challenge                                        | Approach                                                                       |
| ------------------------------------------------ | ------------------------------------------------------------------------------ |
| Different JSON shapes per airline                | Per-provider `normalizeOne` into `entity.Flight`                               |
| Time formats (RFC3339, `+0700`, naive + IANA tz) | `util.ParseDateTime`                                                           |
| Timezone labels                                  | `tz_label`: WIB / WITA / WIT from offset (+7/+8/+9)                            |
| Missing optional fields                          | Pointers / defaults; `ValidFlight` drops bad rows                              |
| Connecting flights                               | Final segment arrival; duration includes layovers                              |
| IDR display                                      | `price.formatted` via `util.FormatIDR`; `amount` stays `int64` for filter/sort |




### Request path (end-to-end)

```
Client
  → middleware (Request-ID → Logger → Recover)
  → search handler (validate request)
  → usecase
      → [one-way] searchFlights(outboundCriteria)
      → [round-trip] searchFlights(outbound) ∥ searchFlights(return) in parallel
          → cache get/set
          → aggregator (parallel providers, 500ms each)
          → filter + sort
  → flat JSON (search_criteria + metadata + outbound_flights + return_flights)
```

