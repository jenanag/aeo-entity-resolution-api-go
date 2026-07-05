package common

import (
	"strings"

	"aeo-entity-resolution-api-go/internal/domain"
)

const (
	ResponseSchemaName = "entity_resolution_response"
	RedactedInput      = "[REDACTED_CONTEXT]"
	RedactedEntity     = "[REDACTED_ENTITY]"
	RedactedTerm       = "[REDACTED_MATCHED_TERM]"
)

func SystemInstructions() string {
	return strings.Join([]string{
		"You are a structured-output service for resolving one candidate entity mention.",
		"Judge only the specific occurrence of matched_term within context.",
		"Use entity and entity_description, when provided, to decide whether that occurrence genuinely refers to the described entity.",
		"Return resolution=match when context clearly supports the target entity, no_match when context clearly indicates an unrelated meaning, and uncertain when context is insufficient.",
		"Provide confidence only when there is a real evidentiary basis; otherwise return null.",
		"Return only JSON matching the provided schema. Do not include text outside the JSON response.",
	}, " ")
}

func BuildUserInput(req domain.ResolveRequest) string {
	var b strings.Builder
	b.WriteString("Entity: ")
	b.WriteString(req.Entity)
	b.WriteByte('\n')
	if req.EntityDescription != nil {
		b.WriteString("Entity description: ")
		b.WriteString(*req.EntityDescription)
		b.WriteByte('\n')
	}
	b.WriteString("Matched term: ")
	b.WriteString(req.MatchedTerm)
	b.WriteByte('\n')
	if req.Language != nil {
		b.WriteString("Language: ")
		b.WriteString(*req.Language)
		b.WriteByte('\n')
	}
	b.WriteString("Context:\n")
	b.WriteString(req.Context)
	b.WriteString("\n\nReturn JSON with matched_term, resolution, confidence, and reasoning for this one candidate only. Do not search for other mentions.\n")
	return b.String()
}

func BuildRedactedUserInput(req domain.ResolveRequest) string {
	redacted := req
	redacted.Entity = RedactedEntity
	if redacted.EntityDescription != nil {
		desc := RedactedEntity
		redacted.EntityDescription = &desc
	}
	redacted.MatchedTerm = RedactedTerm
	redacted.Context = RedactedInput
	return BuildUserInput(redacted)
}

func ResponseSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"matched_term", "resolution", "confidence", "reasoning"},
		"properties": map[string]any{
			"matched_term": map[string]any{"type": "string"},
			"resolution": map[string]any{
				"type": "string",
				"enum": []string{domain.ResolutionMatch, domain.ResolutionNoMatch, domain.ResolutionUncertain},
			},
			"confidence": map[string]any{"type": []string{"number", "null"}, "minimum": 0, "maximum": 1},
			"reasoning":  map[string]any{"type": "string"},
		},
	}
}
