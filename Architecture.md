# Architecture

Stateless internal microservice for confirming whether a single candidate mention actually refers to a specified entity.

## Dependency graph

`cmd/server` wires dependencies into `internal/api`, which calls `internal/service`, which calls the domain provider interface implemented by adapter packages under `internal/provider/{name}`. Provider adapters reuse `internal/provider/common` for prompt, schema, parsing, redacted debug payload, and raw response body capture behavior.

```text
cmd/server -> api -> service -> domain.Resolver <- provider/openai
                                      ^                    |
                                      |                    v
                                  provider/common <- provider factory
config ----^
```

## Request lifecycle

1. API receives `POST /api/v1/resolve-entity` for exactly one candidate mention.
2. Body size is capped by `MAX_REQUEST_BODY_BYTES` before JSON parsing.
3. JSON is decoded strictly; unknown fields such as candidate arrays are rejected.
4. Validation requires `provider`, `model`, `api_key`, `entity`, `matched_term`, and `context`.
5. Validation rejects requests where `context` does not contain `matched_term` as a case-insensitive substring.
6. The service selects one provider through the factory and wraps exactly one provider call with `PROVIDER_CALL_TIMEOUT`.
7. The provider adapter builds an SDK request from shared `provider/common` prompt and schema helpers. Optional `entity_description` and `language` are omitted from the prompt when nil.
8. Provider common parsing validates structured output strictly and normalizes any unknown `resolution` label to `uncertain`.
9. API serializes one plain response object, not a list.

## Resolution semantics

The service uses a three-state enum: `match`, `no_match`, and `uncertain`. `uncertain` is used when the context is too thin or ambiguous to support either a match or no-match judgment. This follows the service family's evidence discipline and prevents forced binary classification.

`confidence` is a nullable float clamped to `[0.0, 1.0]`. It remains `null` when no genuine score is supported. `resolution: uncertain` with a non-null confidence is valid when the model is confident the case is genuinely ambiguous.

## Security/redaction

Provider API keys are request-scoped only. Never log or persist API keys. Do not log `context`, `entity`, `entity_description`, or `matched_term`. Debug provider request payloads must redact sensitive input placeholders such as `[REDACTED_CONTEXT]`, `[REDACTED_ENTITY]`, and `[REDACTED_MATCHED_TERM]`, and must exclude `api_key`.

## Non-goals

The service does not perform batch processing, mention searching, external knowledge-base/entity linking, identification of alternative entities for `no_match`, aggregation/counting, persistence, caching, retries, or calls to other internal services.

## Statelessness

There is no persistence, cache, mutable global state, retry state, or in-memory cross-request state. Each request is handled independently.
