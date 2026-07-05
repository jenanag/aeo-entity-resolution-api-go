package common

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"aeo-entity-resolution-api-go/internal/domain"
)

func TestBuildUserInputOptionalFields(t *testing.T) {
	req := domain.ResolveRequest{Entity: "Acme Corp", MatchedTerm: "Acme", Context: "Acme offers software discounts."}
	prompt := BuildUserInput(req)
	if strings.Contains(prompt, "Entity description:") || strings.Contains(prompt, "Language:") {
		t.Fatalf("optional fields should be omitted: %s", prompt)
	}

	desc := "A software company"
	lang := "en"
	req.EntityDescription = &desc
	req.Language = &lang
	prompt = BuildUserInput(req)
	if !strings.Contains(prompt, "Entity description: A software company") || !strings.Contains(prompt, "Language: en") {
		t.Fatalf("optional fields should be included: %s", prompt)
	}
}

func TestBuildRedactedUserInput(t *testing.T) {
	desc := "Sensitive description"
	req := domain.ResolveRequest{Entity: "Sensitive Entity", EntityDescription: &desc, MatchedTerm: "Secret", Context: "Secret context"}
	prompt := BuildRedactedUserInput(req)
	for _, leaked := range []string{"Sensitive Entity", "Sensitive description", "Secret context"} {
		if strings.Contains(prompt, leaked) {
			t.Fatalf("redacted prompt leaked %q: %s", leaked, prompt)
		}
	}
	if !strings.Contains(prompt, RedactedInput) || !strings.Contains(prompt, RedactedEntity) || !strings.Contains(prompt, RedactedTerm) {
		t.Fatalf("missing redaction placeholders: %s", prompt)
	}
}

func TestResponseSchemaAndParser(t *testing.T) {
	if SystemInstructions() == "" || ResponseSchema()["type"] != "object" {
		t.Fatal("missing instructions or schema")
	}
	conf := 1.4
	body := `{"matched_term":"Acme","resolution":"brand_awareness","confidence":1.4,"reasoning":"unclear"}`
	got, err := ParseProviderResponse("fallback", body)
	if err != nil {
		t.Fatal(err)
	}
	if got.Resolution != domain.ResolutionUncertain || got.Confidence == nil || *got.Confidence != 1 || conf == 0 {
		t.Fatalf("fallback/clamp failed: %#v", got)
	}

	got, err = ParseProviderResponse("Acme", `{"matched_term":"Acme","resolution":"uncertain","confidence":null,"reasoning":"thin context"}`)
	if err != nil {
		t.Fatal(err)
	}
	if got.Confidence != nil || got.Resolution != domain.ResolutionUncertain {
		t.Fatalf("null confidence failed: %#v", got)
	}
}

func TestParseProviderResponseMalformed(t *testing.T) {
	cases := []string{
		`not-json`,
		`{"matched_term":"Acme","resolution":"match","confidence":0.7}`,
		`{"matched_term":"Acme","resolution":"match","confidence":0.7,"reasoning":"ok","extra":true}`,
		`{"matched_term":"Acme","resolution":"","confidence":0.7,"reasoning":"ok"}`,
	}
	for _, body := range cases {
		if _, err := ParseProviderResponse("Acme", body); err == nil {
			t.Fatalf("expected parse error for %s", body)
		}
	}
}

func TestCaptureResponseBody(t *testing.T) {
	resp := &http.Response{Body: io.NopCloser(strings.NewReader("raw"))}
	var raw string
	got, err := CaptureResponseBody(resp, &raw)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(got.Body)
	if raw != "raw" || string(body) != "raw" {
		t.Fatalf("capture failed raw=%q body=%q", raw, string(body))
	}
}
