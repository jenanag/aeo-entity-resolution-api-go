package common

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"aeo-entity-resolution-api-go/internal/domain"
)

type ProviderResponse struct {
	MatchedTerm string   `json:"matched_term"`
	Resolution  string   `json:"resolution"`
	Confidence  *float64 `json:"confidence"`
	Reasoning   string   `json:"reasoning"`
}

func ParseProviderResponse(fallbackMatchedTerm, body string) (domain.EntityResolutionResult, error) {
	decoder := json.NewDecoder(bytes.NewBufferString(body))
	decoder.DisallowUnknownFields()
	var raw map[string]json.RawMessage
	if err := decoder.Decode(&raw); err != nil {
		return domain.EntityResolutionResult{}, err
	}
	if err := ensureEOF(decoder); err != nil {
		return domain.EntityResolutionResult{}, err
	}
	if len(raw) != 4 {
		return domain.EntityResolutionResult{}, fmt.Errorf("expected exactly matched_term, resolution, confidence, and reasoning fields")
	}
	for _, key := range []string{"matched_term", "resolution", "confidence", "reasoning"} {
		if _, ok := raw[key]; !ok {
			return domain.EntityResolutionResult{}, fmt.Errorf("%s is required", key)
		}
	}
	for key := range raw {
		switch key {
		case "matched_term", "resolution", "confidence", "reasoning":
		default:
			return domain.EntityResolutionResult{}, fmt.Errorf("unexpected field %q", key)
		}
	}

	var parsed ProviderResponse
	if err := json.Unmarshal(raw["matched_term"], &parsed.MatchedTerm); err != nil {
		return domain.EntityResolutionResult{}, err
	}
	if err := json.Unmarshal(raw["resolution"], &parsed.Resolution); err != nil {
		return domain.EntityResolutionResult{}, err
	}
	if string(raw["confidence"]) != "null" {
		var confidence float64
		if err := json.Unmarshal(raw["confidence"], &confidence); err != nil {
			return domain.EntityResolutionResult{}, err
		}
		parsed.Confidence = &confidence
	}
	if err := json.Unmarshal(raw["reasoning"], &parsed.Reasoning); err != nil {
		return domain.EntityResolutionResult{}, err
	}
	if strings.TrimSpace(parsed.Resolution) == "" {
		return domain.EntityResolutionResult{}, fmt.Errorf("resolution is required")
	}
	matchedTerm := strings.TrimSpace(parsed.MatchedTerm)
	if matchedTerm == "" {
		matchedTerm = fallbackMatchedTerm
	}
	return domain.EntityResolutionResult{
		MatchedTerm: matchedTerm,
		Resolution:  domain.NormalizeResolution(parsed.Resolution),
		Confidence:  domain.NormalizeConfidence(parsed.Confidence),
		Reasoning:   strings.TrimSpace(parsed.Reasoning),
	}, nil
}

func ensureEOF(decoder *json.Decoder) error {
	var extra any
	if err := decoder.Decode(&extra); err == nil {
		return fmt.Errorf("unexpected trailing data")
	} else if !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}
