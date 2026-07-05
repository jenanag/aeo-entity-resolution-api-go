package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"aeo-entity-resolution-api-go/internal/domain"

	ut "github.com/go-playground/universal-translator"
)

type mockUseCase struct {
	resp     *domain.ResolveResponse
	err      error
	captured domain.ResolveRequest
}

func (m *mockUseCase) ResolveEntity(_ context.Context, req domain.ResolveRequest) (*domain.ResolveResponse, error) {
	m.captured = req
	if m.err != nil {
		return nil, m.err
	}
	return m.resp, nil
}

func TestResolveEntitySuccessAndDebugRedaction(t *testing.T) {
	confidence := 0.86
	mock := &mockUseCase{resp: &domain.ResolveResponse{
		EntityResolutionResult: domain.EntityResolutionResult{MatchedTerm: "Acme", Resolution: domain.ResolutionMatch, Confidence: &confidence, Reasoning: "software context"},
		Debug:                  &domain.DebugInfo{ProviderRawResponse: `{"ok":true}`, ProviderRequestPayload: `{"input":"[REDACTED_CONTEXT]","model":"gpt-5.5"}`, DurationMS: 7},
	}}
	body := `{"provider":"openai","model":"gpt-5.5","api_key":"sk-secret","entity":"Acme Corp","entity_description":"A software company","matched_term":"Acme","context":"Acme offers software discounts.","language":"en","debug":true}`
	rr := postJSON(newTestHandler(mock), `/api/v1/resolve-entity`, body)
	if rr.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String())
	}
	var got ResolveEntityResponseDTO
	mustDecode(t, rr.Body, &got)
	if got.MatchedTerm != "Acme" || got.Resolution != domain.ResolutionMatch || got.Confidence == nil || *got.Confidence != confidence || got.Debug == nil {
		t.Fatalf("unexpected response %#v", got)
	}
	if mock.captured.APIKey != "sk-secret" || mock.captured.EntityDescription == nil || mock.captured.Language == nil {
		t.Fatalf("request not forwarded %#v", mock.captured)
	}
	encoded := rr.Body.String()
	if strings.Contains(encoded, "sk-secret") || strings.Contains(got.Debug.ProviderRequestPayload, "sk-secret") {
		t.Fatalf("api key leaked: %s", encoded)
	}
}

func TestResolveEntitySuccessDebugFalseOmitsDebugAndNullConfidence(t *testing.T) {
	mock := &mockUseCase{resp: &domain.ResolveResponse{EntityResolutionResult: domain.EntityResolutionResult{MatchedTerm: "Acme", Resolution: domain.ResolutionUncertain, Reasoning: "thin context"}}}
	rr := postJSON(newTestHandler(mock), `/api/v1/resolve-entity`, `{"provider":"openai","model":"gpt-5.5","api_key":"sk","entity":"Acme Corp","matched_term":"Acme","context":"Acme."}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String())
	}
	if mock.captured.EntityDescription != nil || mock.captured.Language != nil {
		t.Fatalf("optional fields should be nil when omitted")
	}
	var raw map[string]any
	mustDecode(t, rr.Body, &raw)
	if _, ok := raw["debug"]; ok || raw["confidence"] != nil {
		t.Fatalf("debug omitted and confidence null expected: %#v", raw)
	}
	if _, ok := raw["resolution"].([]any); ok {
		t.Fatalf("resolution must be a scalar, not an array: %#v", raw)
	}
}

func TestResolveEntityValidation(t *testing.T) {
	tests := []string{
		`{"provider":"","model":"gpt-5.5","api_key":"sk","entity":"Acme","matched_term":"Acme","context":"Acme"}`,
		`{"provider":"openai","model":"","api_key":"sk","entity":"Acme","matched_term":"Acme","context":"Acme"}`,
		`{"provider":"openai","model":"gpt-5.5","api_key":"","entity":"Acme","matched_term":"Acme","context":"Acme"}`,
		`{"provider":"openai","model":"gpt-5.5","api_key":"sk","entity":"   ","matched_term":"Acme","context":"Acme"}`,
		`{"provider":"openai","model":"gpt-5.5","api_key":"sk","entity":"Acme","matched_term":"   ","context":"Acme"}`,
		`{"provider":"openai","model":"gpt-5.5","api_key":"sk","entity":"Acme","matched_term":"Acme","context":"   "}`,
		`{"provider":"openai","model":"gpt-5.5","api_key":"sk","entity":"Acme","matched_term":"Acme","context":"Acme","entity_description":"   "}`,
		`{"provider":"openai","model":"gpt-5.5","api_key":"sk","entity":"Acme","matched_term":"Acme","context":"Acme","language":"eng"}`,
		`{"provider":"openai","model":"gpt-5.5","api_key":"sk","entity":"Acme","matched_term":"Banana","context":"Acme only"}`,
		`{"provider":"openai","model":"gpt-5.5","api_key":"sk","entity":"Acme","matched_term":"Acme","context":"Acme","debug":"yes"}`,
		`{"provider":"openai","model":"gpt-5.5","api_key":"sk","entity":"Acme","candidates":[{"matched_term":"Acme"}],"context":"Acme"}`,
	}
	for _, body := range tests {
		rr := postJSON(newTestHandler(&mockUseCase{}), `/api/v1/resolve-entity`, body)
		if rr.Code != http.StatusBadRequest {
			t.Fatalf("body %s status=%d response=%s", body, rr.Code, rr.Body.String())
		}
		var got domain.ValidationErrorResponse
		mustDecode(t, rr.Body, &got)
		if got.Code != domain.CodeValidationError {
			t.Fatalf("unexpected error %#v", got)
		}
	}
}

func TestResolveEntityErrorDebugPaths(t *testing.T) {
	debug := &domain.DebugInfo{ProviderRawResponse: `not-json`, ProviderRequestPayload: `{"input":"[REDACTED_CONTEXT]"}`, DurationMS: 1}
	appErr := domain.NewProviderDebugError(domain.CodeMalformedProviderResponse, "provider response could not be parsed", errors.New("bad"), debug)

	rr := postJSON(newTestHandler(&mockUseCase{err: appErr}), `/api/v1/resolve-entity`, `{"provider":"openai","model":"gpt-5.5","api_key":"sk","entity":"Acme","matched_term":"Acme","context":"Acme","debug":true}`)
	if rr.Code != http.StatusBadGateway {
		t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String())
	}
	var debugResp domain.ErrorResponse
	mustDecode(t, rr.Body, &debugResp)
	if debugResp.Debug == nil || debugResp.ProviderRawResponse != "" {
		t.Fatalf("expected debug error response: %#v", debugResp)
	}

	rr = postJSON(newTestHandler(&mockUseCase{err: appErr}), `/api/v1/resolve-entity`, `{"provider":"openai","model":"gpt-5.5","api_key":"sk","entity":"Acme","matched_term":"Acme","context":"Acme","debug":false}`)
	if rr.Code != http.StatusBadGateway {
		t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String())
	}
	var rawResp domain.ErrorResponse
	mustDecode(t, rr.Body, &rawResp)
	if rawResp.ProviderRawResponse == "" || rawResp.Debug != nil {
		t.Fatalf("expected raw non-debug error response: %#v", rawResp)
	}
}

func TestHealthAndMiddleware(t *testing.T) {
	handler := newTestHandler(&mockUseCase{})
	for _, path := range []string{"/live", "/ready", "/health"} {
		rr := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("X-Request-ID", "rid")
		handler.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK || rr.Header().Get("X-Request-ID") != "rid" {
			t.Fatalf("%s status=%d request_id=%q", path, rr.Code, rr.Header().Get("X-Request-ID"))
		}
	}
}

func TestAdditionalHandlerBranches(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	validator, err := NewRequestValidator()
	if err != nil {
		t.Fatal(err)
	}
	notReady := NewRouter(NewHandler(&mockUseCase{}, validator, logger, 32768, false), logger)
	rr := httptest.NewRecorder()
	notReady.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/ready", nil))
	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("ready status=%d", rr.Code)
	}

	panicHandler := RecoveryMiddleware(logger)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") }))
	rr = httptest.NewRecorder()
	panicHandler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/panic", nil))
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("panic status=%d", rr.Code)
	}
	if validationDecodeMessage(errors.New("http: request body too large")) != "request body too large" || defaultMessage("unknown") == "" {
		t.Fatal("default messages missing")
	}
	appErr := domain.NewError(domain.CodeProviderTimeout, "", nil)
	rr = postJSON(newTestHandler(&mockUseCase{err: appErr}), `/api/v1/resolve-entity`, `{"provider":"openai","model":"gpt-5.5","api_key":"sk","entity":"Acme","matched_term":"Acme","context":"Acme"}`)
	if rr.Code != http.StatusGatewayTimeout {
		t.Fatalf("timeout status=%d body=%s", rr.Code, rr.Body.String())
	}
}

func TestValidatorFieldNameAndMessages(t *testing.T) {
	if jsonFieldName("EntityDescription") != "entity_description" || jsonFieldName("MaxURLCount") != "max_u_r_l_count" {
		t.Fatalf("unexpected field name")
	}
	if validationFieldMessage("count", fakeFieldError{tag: "gt", param: "0"}) != "count must be greater than 0" {
		t.Fatalf("unexpected gt message")
	}
	if validationFieldMessage("field", fakeFieldError{tag: "other"}) != "field is invalid" {
		t.Fatalf("unexpected default message")
	}
}

func newTestHandler(svc *mockUseCase) http.Handler {
	validator, err := NewRequestValidator()
	if err != nil {
		panic(err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewRouter(NewHandler(svc, validator, logger, 32768, true), logger)
}

func postJSON(handler http.Handler, path, body string) *httptest.ResponseRecorder {
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(rr, req)
	return rr
}

func mustDecode(t *testing.T, body *bytes.Buffer, out any) {
	t.Helper()
	if err := json.Unmarshal(body.Bytes(), out); err != nil {
		t.Fatalf("decode %s: %v", body.String(), err)
	}
}

type fakeFieldError struct{ tag, param string }

func (f fakeFieldError) Tag() string                       { return f.tag }
func (f fakeFieldError) ActualTag() string                 { return f.tag }
func (f fakeFieldError) Namespace() string                 { return "" }
func (f fakeFieldError) StructNamespace() string           { return "" }
func (f fakeFieldError) Field() string                     { return "" }
func (f fakeFieldError) StructField() string               { return "" }
func (f fakeFieldError) Value() any                        { return nil }
func (f fakeFieldError) Param() string                     { return f.param }
func (f fakeFieldError) Kind() reflect.Kind                { return reflect.String }
func (f fakeFieldError) Type() reflect.Type                { return reflect.TypeOf("") }
func (f fakeFieldError) Translate(ut ut.Translator) string { return "" }
func (f fakeFieldError) Error() string                     { return "" }
