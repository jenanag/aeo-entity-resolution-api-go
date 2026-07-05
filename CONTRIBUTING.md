# Contributing

This service is scaffolded from `service-template` and should keep the template conventions for statelessness, request-scoped provider credentials, typed errors, strict JSON decoding, redacted debug payloads, and provider isolation.

## Domain contract

`aeo-entity-resolution-api-go` resolves exactly one candidate mention per request. Do not add batch processing, mention searching, aggregation, external knowledge-base/entity-linking, or calls to other internal services.

The response uses a three-state enum:

- `match`
- `no_match`
- `uncertain`

Use `uncertain` whenever the context does not support a clear judgment. Do not force a binary answer. Unknown provider labels must fall back to `uncertain`.

## Development checks

Before submitting changes:

```bash
go mod tidy
go test ./...
make test
make lint
make swagger
```

Keep coverage at or above the service-family target. Add tests for validation, redaction, parser strictness, debug behavior, and OpenAI mocked-provider behavior when changing those paths.

## Security and logging

Never log or persist `api_key`, `context`, `entity`, `entity_description`, or `matched_term`. Debug provider request payloads must exclude `api_key` and redact sensitive input fields.

