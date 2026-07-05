package api

import "aeo-entity-resolution-api-go/internal/domain"

type ResolveEntityRequestDTO struct {
	Provider          string  `json:"provider" validate:"required" example:"openai"`
	Model             string  `json:"model" validate:"required" example:"gpt-5.5"`
	APIKey            string  `json:"api_key" validate:"required" example:"sk-..."`
	Entity            string  `json:"entity" validate:"required" example:"Acme Corp"`
	EntityDescription *string `json:"entity_description,omitempty" validate:"omitempty,trimmed_required" example:"A project management software company"`
	MatchedTerm       string  `json:"matched_term" validate:"required" example:"Acme"`
	Context           string  `json:"context" validate:"required" example:"Our comparison found that Acme also offers many discounts."`
	Language          *string `json:"language,omitempty" validate:"omitempty,iso639_1_basic" example:"en"`
	Debug             bool    `json:"debug,omitempty" example:"false"`
}

type ResolveEntityResponseDTO struct {
	MatchedTerm string            `json:"matched_term" example:"Acme"`
	Resolution  string            `json:"resolution" example:"match" enums:"match,no_match,uncertain"`
	Confidence  *float64          `json:"confidence" example:"0.86"`
	Reasoning   string            `json:"reasoning" example:"The surrounding text discusses software discounts, consistent with Acme Corp."`
	Debug       *domain.DebugInfo `json:"debug,omitempty"`
}

func (r ResolveEntityRequestDTO) toDomain() domain.ResolveRequest {
	return domain.ResolveRequest{
		Provider:          r.Provider,
		Model:             r.Model,
		APIKey:            r.APIKey,
		Entity:            r.Entity,
		EntityDescription: r.EntityDescription,
		MatchedTerm:       r.MatchedTerm,
		Context:           r.Context,
		Language:          r.Language,
		Debug:             r.Debug,
	}
}

func fromDomain(resp *domain.ResolveResponse, includeDebug bool) ResolveEntityResponseDTO {
	var out ResolveEntityResponseDTO
	if resp != nil {
		out.MatchedTerm = resp.MatchedTerm
		out.Resolution = resp.Resolution
		out.Confidence = resp.Confidence
		out.Reasoning = resp.Reasoning
		if includeDebug {
			out.Debug = resp.Debug
		}
	}
	return out
}
