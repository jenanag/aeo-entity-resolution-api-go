# API

## POST `/api/v1/resolve-entity`

Determine whether one candidate mention genuinely refers to the specified entity, using only the provided surrounding context.

### Request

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

Required fields: `provider`, `model`, `api_key`, `entity`, `matched_term`, `context`.

Optional fields:

- `entity_description`: non-empty string when provided; omitted from the provider prompt when absent.
- `language`: ISO 639-1 hint, for example `en`; omitted from the provider prompt when absent.
- `debug`: boolean.

Validation rejects the request when `context` does not contain `matched_term` as a case-insensitive substring. This catches wiring errors from upstream mention extraction.

Batch inputs are not accepted. Unknown JSON fields such as `candidates` are rejected as `validation_error`.

### Response

```json
{
  "matched_term": "Acme",
  "resolution": "match",
  "confidence": 0.86,
  "reasoning": "The surrounding text discusses software discounts, consistent with Acme Corp being the subject, not an unrelated business of the same name."
}
```

`resolution` is always one of:

- `match`
- `no_match`
- `uncertain`

Unknown provider labels are normalized to `uncertain`; they are never passed through and never coerced to `match` or `no_match`.

`confidence` is a nullable float in `[0.0, 1.0]`. `null` means there is no genuine basis for a score. `uncertain` can still have non-null confidence when the ambiguity itself is well-supported.

`reasoning` is a short human-readable audit/debug explanation.

### Debug response

When `debug` is `true`, success responses include provider raw response and a redacted provider request payload:

```json
{
  "matched_term": "Acme",
  "resolution": "match",
  "confidence": 0.86,
  "reasoning": "...",
  "debug": {
    "provider_raw_response": "...",
    "provider_request_payload": "{... redacted context/entity/matched_term, no api_key ...}",
    "duration_ms": 842
  }
}
```

`api_key` is request-scoped only and is never logged, cached, persisted, or returned. `context`, `entity`, `entity_description`, and `matched_term` are redacted from debug provider request payloads.

## Health

```json
GET /live   -> 200 {"status":"ok"}
GET /ready  -> 200 {"status":"ready"}
GET /health -> 200 {"status":"healthy"}
```

If not ready:

```json
{"code":"internal_error","message":"service not ready"}
```

## Errors

Provider failures use `provider_unavailable`, provider timeouts use `provider_timeout`, malformed provider JSON uses `malformed_provider_response`, unsupported provider names use `invalid_provider`, and request validation failures use `validation_error`.

## Non-goals

This API does not perform batch processing, mention searching, external knowledge-base/entity linking, identification of alternative entities for `no_match`, aggregation/counting, or calls to other internal services.
