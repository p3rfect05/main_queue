# Priority Message Queue

A small HTTP service for routing JSON messages through a queue using dynamic,
namespace-specific priority rules.

The service accepts arbitrary JSON payloads, calculates their priority from
request headers, stores them in PostgreSQL, and lets consumers read messages by
namespace and priority in FIFO order.

## Why This Exists

Many systems need more than a plain FIFO queue. Some messages must be processed
sooner because they come from important users, internal clients, paid plans, or
critical business flows.

This project solves that problem by separating two concerns:

- producers send normal JSON messages with headers;
- priority rules decide how important each message is.

That means priority logic can be changed per namespace without changing producer
code.

## How It Works

Each namespace has its own rule set:

- `priority_scale` defines the ordered list of available priorities;
- `header_rules` map request header values to priorities;
- `default_priority` is the namespace fallback priority;
- `strategy` decides how to combine priorities when several headers match.

Supported strategies:

- `MAX` chooses the highest priority from all matched headers;
- `MIN` chooses the lowest priority;
- `AVG` averages priority positions and rounds with `Ceil`, `Floor`, or `Round`;
- `FIRSTMATCH` uses the first matched header from `header_order`.

When a consumer reads from `/api/queue`, messages are selected by
`namespace + priority`, returned in FIFO order inside that priority, and moved to
`pending`. A later `/api/ack` deletes processed messages. If a consumer does not
ack in time, the background requeue worker moves expired pending messages back to
`active`.

## Requirements

- Go 1.25+
- Docker / Docker Compose
- `make`
- `migrate` CLI for local migrations
- `oapi-codegen` only if you need to regenerate OpenAPI code

## Run Locally

Start PostgreSQL:

```bash
docker compose up -d postgres
```

Create or update `build/local/.env`:

```env
POSTGRES_URL=postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable
HTTP_SERVER_LISTEN_PORT=8010
REQUEUE_TIMEOUT=1s
REQUEUE_BATCH=100
MESSAGE_SIZE_BYTES=4096
UPDATE_RULES_IN_MEMORY=1s
```

Apply migrations:

```bash
make pg_migrate_up
```

Run the service:

```bash
make run
```

The API will be available under:

```text
http://localhost:8010/api
```

## Make Commands

```bash
make run
```

Loads environment variables from `build/local/.env` and starts the HTTP server.

```bash
make pg_migrate_up
```

Applies all PostgreSQL migrations from `build/migrations`.

```bash
make gen_openapi
```

Regenerates server code from `docs/openapi/server-swagger.yaml`.

```bash
make pg_migr name=create_some_table
```

Creates a new SQL migration pair in `build/migrations`.

## API Quick Start

Save rules for a namespace:

```bash
curl -X POST 'http://localhost:8010/api/rules' \
  -H 'Content-Type: application/json' \
  -d '{
    "namespace": "market",
    "priority_scale": ["optional", "low", "medium", "high", "critical"],
    "header_rules": {
      "x-user-plan": {
        "default_priority": "medium",
        "value_to_priority": {
          "free": "low",
          "vip": "high",
          "enterprise": "critical"
        }
      },
      "x-client-type": {
        "default_priority": "medium",
        "value_to_priority": {
          "internal": "high",
          "partner": "medium"
        }
      }
    },
    "default_priority": "low",
    "strategy": {
      "strategy_type": "MAX",
      "header_order": ["x-user-plan", "x-client-type"],
      "avg_algorithm": "Ceil"
    }
  }'
```

Rules are cached in memory by a background worker, so wait up to
`UPDATE_RULES_IN_MEMORY` before using newly saved rules.

Enqueue a message:

```bash
curl -X POST 'http://localhost:8010/api/enqueue?namespace=market' \
  -H 'Content-Type: application/json' \
  -H 'x-user-plan: enterprise' \
  -H 'x-client-type: partner' \
  -d '{"order_id": 42, "event": "created"}'
```

With the rules above, this message gets priority `critical`: `x-user-plan`
maps `enterprise` to `critical`, `x-client-type` maps `partner` to `medium`,
and the `MAX` strategy picks the highest priority.

Read messages by priority:

```bash
curl 'http://localhost:8010/api/queue?namespace=market&priority=critical&number_of_messages=10'
```

Acknowledge processed messages:

```bash
curl -X POST 'http://localhost:8010/api/ack' \
  -H 'Content-Type: application/json' \
  -d '["<message-id>"]'
```

## Understanding `example.yaml`

`example.yaml` describes the same priority model in a compact, human-friendly
form:

```yaml
namespaces:
  market:
    priority_scale:
      - optional
      - low
      - medium
      - high
      - critical
```

The `market` namespace has five priority levels. Their order matters: lower
items are considered more important by `max`, so `critical` is higher than
`high`, and `high` is higher than `medium`.

```yaml
headers:
  x-user-plan:
    default: medium
    map:
      free: low
      vip: high
      enterprise: critical
```

For the `x-user-plan` header:

- `free` becomes `low`;
- `vip` becomes `high`;
- `enterprise` becomes `critical`;
- any other value becomes `medium`.

```yaml
x-client-type:
  default: medium
  map:
    internal: high
    partner: medium
```

For the `x-client-type` header, internal clients are promoted to `high`, partner
clients stay at `medium`, and unknown values also become `medium`.

```yaml
strategy:
  type: max
  header_order:
    - x-user-plan
    - x-client-type
  avg:
    rounding: ceil
```

The selected strategy is `max`, so the service calculates a priority for every
matched header and picks the highest one. `header_order` is only needed for
`first_match`, and `avg.rounding` is only used by `avg`.

```yaml
default_priority: low
```

If the namespace has no header rules, the namespace-level fallback priority is
`low`. When header rules exist, each configured header uses its own `default`
value for unknown header values.

Example result:

- headers `x-user-plan: vip` and `x-client-type: internal` produce `high`;
- headers `x-user-plan: enterprise` and `x-client-type: partner` produce `critical`;
- unknown values for configured headers fall back according to the header defaults;
- requests without configured headers should be handled intentionally by producers
  or by adding a rule for a header they always send.

Note: the current service does not load `example.yaml` directly. Runtime rules
are stored through the `/api/rules` endpoint and then cached in memory.

## Tests

Run the functional test suite:

```bash
go test ./...
```

The tests use Testcontainers and start their own PostgreSQL container.
