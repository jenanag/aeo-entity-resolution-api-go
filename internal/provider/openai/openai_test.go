package openai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"aeo-entity-resolution-api-go/internal/domain"
	"aeo-entity-resolution-api-go/internal/provider/common"
)

func TestProviderRequestPayloadRedactsAndExcludesAPIKey(t *testing.T) {
	payload := providerRequestPayload(domain.ResolveRequest{APIKey: "sk-secret", Model: "gpt-5.5", Entity: "Acme Corp", MatchedTerm: "Acme", Context: "Acme secret context"})
	for _, leaked := range []string{"sk-secret", "Acme secret context", "Acme Corp"} {
		if strings.Contains(payload, leaked) {
			t.Fatalf("payload leaked sensitive data %q: %s", leaked, payload)
		}
	}
	if !strings.Contains(payload, common.RedactedInput) || !strings.Contains(payload, common.ResponseSchemaName) {
		t.Fatalf("payload missing redaction/schema: %s", payload)
	}
}

func TestResponseParams(t *testing.T) {
	params := responseParams(domain.ResolveRequest{Model: "gpt-5.5", Entity: "Acme Corp", MatchedTerm: "Acme", Context: "Acme offers discounts"})
	if params.Model != "gpt-5.5" {
		t.Fatalf("unexpected model %#v", params.Model)
	}
	body, err := json.Marshal(params)
	if err != nil {
		t.Fatal(err)
	}
	payload := string(body)
	if !strings.Contains(payload, "Acme offers discounts") || !strings.Contains(payload, "json_schema") || !strings.Contains(payload, common.ResponseSchemaName) {
		t.Fatalf("unexpected params payload %s", payload)
	}
}

func TestOpenAIProviderResolveCases(t *testing.T) {
	cases := []struct {
		name       string
		output     string
		resolution string
	}{
		{"match", `{"matched_term":"Acme","resolution":"match","confidence":0.86,"reasoning":"software context"}`, domain.ResolutionMatch},
		{"no_match", `{"matched_term":"Acme","resolution":"no_match","confidence":0.91,"reasoning":"about a cartoon coyote"}`, domain.ResolutionNoMatch},
		{"uncertain", `{"matched_term":"Acme","resolution":"uncertain","confidence":0.77,"reasoning":"too little context"}`, domain.ResolutionUncertain},
		{"unknown", `{"matched_term":"Acme","resolution":"brand","confidence":null,"reasoning":"unsupported label"}`, domain.ResolutionUncertain},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/responses" || r.Method != http.MethodPost {
					t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				if got := r.Header.Get("Authorization"); !strings.Contains(got, "sk-test") {
					t.Fatalf("missing auth header: %s", got)
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(openAIResponse(tc.output))
			}))
			defer server.Close()

			provider := NewOpenAIProviderWithBaseURL(server.Client(), server.URL)
			resp, err := provider.Resolve(context.Background(), domain.ResolveRequest{APIKey: "sk-test", Model: "gpt-5.5", Entity: "Acme Corp", MatchedTerm: "Acme", Context: "Acme offers discounts"})
			if err != nil {
				t.Fatal(err)
			}
			if resp.Resolution != tc.resolution || resp.MatchedTerm != "Acme" || resp.Debug == nil || resp.Debug.ProviderRawResponse == "" {
				t.Fatalf("unexpected response %#v", resp)
			}
		})
	}
}

func TestOpenAIProviderResolveMalformedProviderResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(openAIResponse(`not-json`))
	}))
	defer server.Close()

	provider := NewOpenAIProviderWithBaseURL(server.Client(), server.URL)
	_, err := provider.Resolve(context.Background(), domain.ResolveRequest{APIKey: "sk-test", Model: "gpt-5.5", Entity: "Acme", MatchedTerm: "Acme", Context: "Acme"})
	if err == nil || domain.ErrorCode(err) != domain.CodeMalformedProviderResponse || domain.ProviderRawResponse(err) == "" {
		t.Fatalf("expected malformed response with raw body, got %v", err)
	}
}

func TestOpenAIProviderResolveUnavailable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "down", http.StatusBadGateway)
	}))
	defer server.Close()

	provider := NewOpenAIProviderWithBaseURL(server.Client(), server.URL)
	_, err := provider.Resolve(context.Background(), domain.ResolveRequest{APIKey: "sk-test", Model: "gpt-5.5", Entity: "Acme", MatchedTerm: "Acme", Context: "Acme"})
	if err == nil || domain.ErrorCode(err) != domain.CodeProviderUnavailable || domain.ProviderRawResponse(err) == "" {
		t.Fatalf("expected provider unavailable with raw body, got %v", err)
	}
}

func openAIResponse(outputText string) map[string]any {
	return map[string]any{
		"id":                  "resp_test",
		"object":              "response",
		"created_at":          0,
		"status":              "completed",
		"model":               "gpt-5.5",
		"parallel_tool_calls": false,
		"output": []any{map[string]any{
			"id":      "msg_test",
			"type":    "message",
			"status":  "completed",
			"role":    "assistant",
			"content": []any{map[string]any{"type": "output_text", "text": outputText}},
		}},
	}
}
