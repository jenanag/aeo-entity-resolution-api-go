# AEO Entity Resolution API

Stateless internal microservice for confirming whether one candidate mention actually refers to a specified entity.

This is Stage 6 of the AEO monitoring pipeline. It runs after mention extraction, which intentionally over-includes candidates. This service judges one occurrence in its provided context; it does not re-scan text, batch candidates, count mentions, or perform canonical entity linking.

## Resolution model

`resolution` is a three-state enum:

- `match` — the context clearly supports that the occurrence refers to the specified entity.
- `no_match` — the context clearly indicates an unrelated meaning or a different entity.
- `uncertain` — the context genuinely lacks enough signal to decide.

`uncertain` is an intentional first-class result, not a failure. It avoids forced binary guesses and matches the wider AEO service-family convention of reporting insufficient evidence honestly.

## API

- `POST /api/v1/resolve-entity`
- `GET /live` → `{"status":"ok"}`
- `GET /ready` → `{"status":"ready"}` when configured and wired
- `GET /health` → `{"status":"healthy"}`
- `GET /swagger/index.html`

Example request:

```json
{
  "provider": "openai",
  "model": "gpt-5.5",
  "api_key": "...",
  "entity": "Acme Corp",
  "entity_description": "A project management software company",
  "matched_term": "Acme",
  "context": "...our comparison found that Acme also offers many discounts on...",
  "language": "en",
  "debug": false
}
```

Example response:

```json
{
  "matched_term": "Acme",
  "resolution": "match",
  "confidence": 0.86,
  "reasoning": "The surrounding text discusses software discounts, consistent with Acme Corp being the subject."
}
```

`confidence` is `null` when the model has no real basis for a score. Unknown model resolution labels are normalized to `uncertain`.

## Architecture

- `cmd/server`: wiring, HTTP server, dependency injection.
- `internal/api`: HTTP handlers, validation, JSON serialization, Swagger annotations.
- `internal/service`: use case and provider invocation timeout.
- `internal/provider`: provider factory.
- `internal/provider/common`: shared provider prompt, strict schema, parser, redacted debug payload, and raw response capture.
- `internal/provider/openai`: OpenAI transport/auth adapter using the official SDK and Responses API.
- `internal/domain`: models, interfaces, typed errors.
- `internal/config`: environment configuration.

## Non-goals

- No batch processing.
- No mention searching or extraction.
- No external knowledge-base/entity-linking resolution.
- No identification of what a `no_match` occurrence refers to instead.
- No aggregation or counting across occurrences.
- No calls to other internal services.
- No auth, caching, persistence, retries, or CORS beyond the template conventions.

## Run locally

```bash
go mod download
go run ./cmd/server
```

## Test, lint, build

```bash
make fmt
make test
make lint
make build
```

## Swagger

```bash
make swagger
```

Swagger UI is available at `/swagger/index.html` when the server runs.

## Docker

```bash
docker compose up --build
```

## Adding a provider

Add a new adapter under `internal/provider/{name}` that implements `domain.Resolver`, then add it to `Factory.NewResolver`. Reuse `internal/provider/common` for shared prompt/schema/parser/raw-capture behavior where possible. Keep transport and auth adapter-specific.
