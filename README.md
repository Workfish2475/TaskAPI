# TaskAPI

A small JSON REST API for tasks, lists and tags, with metrics endpoints for charting task completion. Built with Go, [Gin](https://github.com/gin-gonic/gin) and GORM on SQLite.

## Contents

- [Quick start](#quick-start)
- [Configuration](#configuration)
- [Authentication](#authentication)
- [Rate limiting](#rate-limiting)
- [Conventions](#conventions)
- [Endpoints](#endpoints)
  - [Health checks](#health-checks)
  - [Tags](#tags)
  - [Lists](#lists)
  - [Tasks](#tasks)
  - [Metrics](#metrics)
- [Examples](#examples)
- [Development](#development)
- [Deployment](#deployment)

## Quick start

```sh
API_TOKEN=change-me go run .
```

The server listens on `:8080` by default. In another terminal:

```sh
curl -H "Authorization: Bearer change-me" http://localhost:8080/api/health-check
```

The server refuses to start if `API_TOKEN` is not set.

## Configuration

All configuration is through environment variables.

| Variable | Required | Default | Description |
| --- | --- | --- | --- |
| `API_TOKEN` | yes | none | Shared secret clients send as a Bearer token. |
| `PORT` | no | `8080` | Port to listen on. |
| `DB_PATH` | no | `app.db` | Path to the SQLite database file. Tables are created automatically on startup. |
| `RATE_LIMIT` | no | `10` | Sustained requests per second allowed per client IP. |
| `BURST_LIMIT` | no | `20` | Maximum burst size per client IP. |
| `clientLimit` | no | `10` | Number of tracked clients above which idle limiter entries (idle for over 10 minutes) are cleaned up. It is not a cap on clients. Note the lowercase name. |
| `TRUSTED_PLATFORM` | no | none | Set to `fly` or `cloudflare` when the app is only reachable through that platform's edge. The client IP is then read from `Fly-Client-IP` or `CF-Connecting-IP`. Any other value stops the app from starting. |
| `TRUSTED_PROXIES` | no | none | Comma-separated IPs or CIDRs of reverse proxies whose `X-Forwarded-For` header is trusted. |

By default **no proxy is trusted**, so `X-Forwarded-For` and similar headers are ignored and the TCP peer address is used as the client IP. If you run behind a reverse proxy without setting `TRUSTED_PLATFORM` or `TRUSTED_PROXIES`, all clients share one rate limit bucket.

Set `GIN_MODE=release` in production to turn off Gin's debug output.

## Authentication

Every endpoint under `/api` requires a Bearer token matching `API_TOKEN`:

```
Authorization: Bearer <API_TOKEN>
```

A missing, malformed or wrong token returns:

```
401 Unauthorized
{"error": "unauthorized"}
```

The only unauthenticated endpoint is `GET /health-check`.

## Rate limiting

Requests are limited per client IP with a token bucket (`RATE_LIMIT` per second, burst of `BURST_LIMIT`). The limiter runs **before** authentication, so requests with bad tokens count against the limit too.

Every response under `/api` includes:

| Header | Meaning |
| --- | --- |
| `X-RateLimit-Limit` | Sustained requests per second. |
| `X-RateLimit-Burst` | Burst size. |
| `X-RateLimit-Remaining` | Whole tokens left in the bucket. |

When the limit is exceeded the API returns `429 Too Many Requests` with `{"error": "rate limit exceeded"}`. Back off and retry.

## Conventions

- Requests and responses are JSON. Send `Content-Type: application/json` on requests with a body.
- Request bodies are limited to **1 MiB**. Larger bodies return `413`.
- Unknown JSON fields are ignored.
- Dates and times are RFC 3339 strings, for example `2026-11-25T17:00:00Z`. Send UTC where you can.
- IDs are positive integers assigned by the server. Any `id` in a request body is ignored.
- Updates are partial: only the fields you send are changed.

### Errors

Errors are returned as `{"error": "<message>"}` with one of these statuses:

| Status | When |
| --- | --- |
| `400` | Malformed JSON, wrong field types, or failed validation. |
| `401` | Missing or invalid token. |
| `404` | The record (or route) doesn't exist. |
| `409` | A tag with that name already exists. |
| `413` | Request body larger than 1 MiB. |
| `429` | Rate limit exceeded. |
| `500` | Server or database failure. The body is always `{"error": "internal server error"}`. |
| `500` | Also returned for every `/api` request if the server was started without `API_TOKEN` (`auth not configured`). |

### Validation rules

| Field | Rule |
| --- | --- |
| `name` (lists, tags), `title` (tasks) | Required, not blank, at most 200 characters. Leading and trailing whitespace is trimmed. |
| `description` | At most 5000 characters. |
| `color` | Optional. Either empty or a hex color: `#RGB`, `#RRGGBB` or `#RRGGBBAA`. |
| Tag `name` | Must be unique. |
| Task `list_id` | Must be `0` (no list) or the ID of an existing list. |
| Task `tags` | Every referenced tag must exist. |

## Endpoints

All paths below are relative to the server root, for example `http://localhost:8080/api/tags`.

### Summary

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/health-check` | Unauthenticated liveness check. |
| `GET` | `/api/health-check` | Authenticated check. |
| `GET` | `/api/tags` | List all tags. |
| `GET` | `/api/tags/:id` | Get one tag. |
| `POST` | `/api/tags` | Create a tag. |
| `PATCH` | `/api/tags/:id` | Update a tag. |
| `DELETE` | `/api/tags/:id` | Delete a tag. |
| `GET` | `/api/lists` | List all lists. |
| `GET` | `/api/lists/:id` | Get one list. |
| `POST` | `/api/lists` | Create a list. |
| `POST` | `/api/lists/:id` | Update a list. |
| `DELETE` | `/api/lists/:id` | Delete a list. |
| `GET` | `/api/tasks` | List all tasks. |
| `GET` | `/api/tasks/:id` | Get one task. |
| `GET` | `/api/tasks/since?date=...` | Incomplete tasks due on or after a date. |
| `POST` | `/api/tasks` | Create a task. |
| `POST` | `/api/tasks/:id` | Update a task. |
| `DELETE` | `/api/tasks/:id` | Delete a task. |
| `GET` | `/api/metrics/tasks/timespan/:timespan` | Task counts over time. |
| `GET` | `/api/metrics/tasks/by-list/:timespan` | Task counts per list. |
| `GET` | `/api/metrics/tasks/by-tag/:timespan` | Task counts per tag. |

> **Note:** lists and tasks are updated with `POST /:id`, while tags are updated with `PATCH /:id`.

### Health checks

`GET /health-check` (no auth)

```json
{"status": "ok"}
```

`GET /api/health-check` (auth required)

```json
{"authed endpoint status": "ok"}
```

### Tags

A tag object:

```json
{"id": 1, "name": "urgent", "color": "#EF4444"}
```

| Field | Type | Notes |
| --- | --- | --- |
| `id` | integer | Server-assigned. |
| `name` | string | Required, unique. |
| `color` | string | Optional hex color. |

**`GET /api/tags`** returns an array of tags.

**`GET /api/tags/:id`** returns one tag, or `404`.

**`POST /api/tags`** creates a tag and returns `201` with the tag.

```json
{"name": "urgent", "color": "#EF4444"}
```

Returns `409` if the name is taken.

**`PATCH /api/tags/:id`** updates `name` and/or `color` and returns the tag. Returns `409` if the new name is taken.

**`DELETE /api/tags/:id`** removes the tag from every task, deletes it, and returns `{"message": "tag deleted"}`.

### Lists

A list object:

```json
{"id": 1, "name": "Work", "description": "Office tasks", "color": "#3B82F6"}
```

| Field | Type | Notes |
| --- | --- | --- |
| `id` | integer | Server-assigned. |
| `name` | string | Required. |
| `description` | string | Optional. |
| `color` | string | Optional hex color. |

**`GET /api/lists`** returns an array of lists.

**`GET /api/lists/:id`** returns one list, or `404`.

**`POST /api/lists`** creates a list and returns `201` with the list.

```json
{"name": "Work", "description": "Office tasks", "color": "#3B82F6"}
```

**`POST /api/lists/:id`** updates any of `name`, `description` and `color`, and returns the list.

**`DELETE /api/lists/:id`** deletes the list and returns `{"message": "list deleted"}`. What happens to the list's tasks depends on a query parameter:

| Query | Effect on the list's tasks |
| --- | --- |
| none (default) | Tasks are kept and detached: their `list_id` becomes `0`. |
| `?include_tasks=true` | The tasks are deleted too, along with their tag links. |

Only the exact value `true` deletes tasks. The whole operation is atomic.

### Tasks

A task object (as returned by the `GET` endpoints):

```json
{
  "id": 1,
  "title": "Ship PR",
  "description": "Before Friday",
  "last_modified": "",
  "priority": 2,
  "color": "#EF4444",
  "completed": false,
  "list_id": 1,
  "list": {"id": 1, "name": "Work", "description": "", "color": "#3B82F6"},
  "tags": [{"id": 1, "name": "urgent", "color": "#EF4444"}],
  "start_date": "2026-11-24T09:00:00Z",
  "due_date": "2026-11-25T17:00:00Z"
}
```

| Field | Type | Notes |
| --- | --- | --- |
| `id` | integer | Server-assigned. |
| `title` | string | Required. |
| `description` | string | Optional. |
| `last_modified` | string | Free-form text stored as sent. The server does not update it. |
| `priority` | integer | Optional, default `0`. No range is enforced. |
| `color` | string | Optional hex color. |
| `completed` | boolean | Default `false`. |
| `list_id` | integer | `0` means no list. |
| `list` | object | Read-only. Populated on `GET` responses. |
| `tags` | array | Populated on `GET` responses. See create and update below. |
| `start_date` | string or null | RFC 3339. |
| `due_date` | string or null | RFC 3339. |

**`GET /api/tasks`** returns every task with `list` and `tags` populated. There is no pagination or filtering yet.

**`GET /api/tasks/:id`** returns one task with `list` and `tags`, or `404`.

**`GET /api/tasks/since?date=<date>`** returns tasks that are **not completed** and have a `due_date` on or after `date`. Tasks with no due date are not included.

- `date` is required and is either `YYYY-MM-DD` (midnight UTC) or an RFC 3339 timestamp, which is converted to UTC.
- A missing or invalid `date` returns `400`.

**`POST /api/tasks`** creates a task and returns `201`. Only these fields are read from the body:

```json
{
  "title": "Ship PR",
  "description": "Before Friday",
  "priority": 2,
  "color": "#EF4444",
  "completed": false,
  "list_id": 1,
  "tags": [{"id": 1}, {"id": 2}],
  "start_date": "2026-11-24T09:00:00Z",
  "due_date": "2026-11-25T17:00:00Z"
}
```

- Tags are attached by ID only: `"tags": [{"id": 1}]`. Any other tag fields in the payload are ignored, and tags are never created or modified through a task.
- A nested `list` object is ignored. Use `list_id`.
- The response includes the attached `tags`, but `list` is not populated. Use `list_id`, or fetch the task with `GET`.

**`POST /api/tasks/:id`** updates a task. Only these fields can be changed:

| Field | Notes |
| --- | --- |
| `title` | Must not be blank. |
| `description` | |
| `completed` | |
| `due_date` | Can be changed but not cleared back to `null`. |
| `start_date` | Can be changed but not cleared back to `null`. |
| `list_id` | Use `0` to detach from a list. |

`priority`, `color` and `tags` cannot currently be changed after creation. The response is the updated task without `list` or `tags` populated, so use `GET` to read those.

**`DELETE /api/tasks/:id`** deletes the task and its tag links and returns `{"message": "task deleted"}`.

### Metrics

All three metrics endpoints take a `:timespan` path value:

| `timespan` | Window |
| --- | --- |
| `today` | The current day. |
| `week` | The current week, Monday to Sunday. |
| `month` | The current calendar month. |
| `year` | The current calendar year. |

Any other value returns `400` with `{"error": "invalid timespan"}`.

Things to know about the numbers:

- Tasks are counted by their **`due_date`**. A task counts toward the window its due date falls in, whether or not it was completed in that window. Tasks without a due date are never counted.
- Windows use the **server's local timezone**, which is UTC on Fly.io. There is no per-request timezone option.
- `start` is inclusive and `end` is exclusive.

#### `GET /api/metrics/tasks/timespan/:timespan`

Counts bucketed over the window: hourly for `today`, daily for `week` and `month`, monthly for `year`. Buckets with no tasks are included with zero counts.

```json
{
  "timespan": "week",
  "start": "2026-11-23T00:00:00Z",
  "end": "2026-11-30T00:00:00Z",
  "total_completed": 1,
  "total_tasks": 2,
  "series": [
    {"date": "2026-11-23T00:00:00Z", "label": "Mon", "completed": 1, "incomplete": 0, "total": 1},
    {"date": "2026-11-24T00:00:00Z", "label": "Tue", "completed": 0, "incomplete": 0, "total": 0}
  ]
}
```

| `timespan` | Buckets | Label format |
| --- | --- | --- |
| `today` | 24 | `09:00` |
| `week` | 7 | `Mon` |
| `month` | one per day | `Nov 24` |
| `year` | 12 | `Nov` |

#### `GET /api/metrics/tasks/by-list/:timespan`

One series entry per list. Lists with no tasks in the window appear with zero counts. Tasks with no list (or whose list no longer exists) are grouped under `"Uncategorized"`.

```json
{
  "timespan": "today",
  "start": "2026-11-24T00:00:00Z",
  "end": "2026-11-25T00:00:00Z",
  "total_completed": 2,
  "total_tasks": 3,
  "series": [
    {"id": 1, "label": "Work", "color": "#3B82F6", "completed": 1, "incomplete": 1, "total": 2},
    {"id": 2, "label": "Home", "color": "#10B981", "completed": 1, "incomplete": 0, "total": 1}
  ]
}
```

`color` is omitted when empty.

#### `GET /api/metrics/tasks/by-tag/:timespan`

Same shape as by-list, with one series entry per tag. A task with several tags is counted once under **each** of its tags, and untagged tasks do not appear in the series. So the series totals can add up to more than `total_tasks`, which counts each task once.

## Examples

Set these once:

```sh
export BASE=http://localhost:8080
export AUTH="Authorization: Bearer change-me"
```

Create a list, a tag, and a task that uses both:

```sh
curl -X POST $BASE/api/lists -H "$AUTH" -H "Content-Type: application/json" \
  -d '{"name": "Work", "color": "#3B82F6"}'

curl -X POST $BASE/api/tags -H "$AUTH" -H "Content-Type: application/json" \
  -d '{"name": "urgent", "color": "#EF4444"}'

curl -X POST $BASE/api/tasks -H "$AUTH" -H "Content-Type: application/json" \
  -d '{"title": "Ship PR", "list_id": 1, "tags": [{"id": 1}], "due_date": "2026-11-25T17:00:00Z"}'
```

Mark the task complete:

```sh
curl -X POST $BASE/api/tasks/1 -H "$AUTH" -H "Content-Type: application/json" \
  -d '{"completed": true}'
```

Get incomplete tasks due from a date onward:

```sh
curl "$BASE/api/tasks/since?date=2026-11-24" -H "$AUTH"
```

Delete a list and all of its tasks:

```sh
curl -X DELETE "$BASE/api/lists/1?include_tasks=true" -H "$AUTH"
```

This week's completion metrics, grouped by list:

```sh
curl $BASE/api/metrics/tasks/by-list/week -H "$AUTH"
```

## Development

Run the tests:

```sh
go vet ./...
go test -race ./...
```

Tests create a throwaway SQLite database per test and call the real router, so they need no setup or network access.

Project layout:

```
main.go        Server entry point
db/            Database connection and migrations
models/        GORM models (List, Tag, Task)
routes/        HTTP handlers, middleware and validation
tests/         API tests
```

## Deployment

The repo includes a `Dockerfile` and a `fly.toml` for [Fly.io](https://fly.io). The Fly config:

- stores the SQLite database on a mounted volume at `/data/todo.db`,
- sets `TRUSTED_PLATFORM=fly` so rate limiting sees each client's real IP,
- forces HTTPS and can stop idle machines.

Set the secret before deploying:

```sh
fly secrets set API_TOKEN=<a long random value>
```
