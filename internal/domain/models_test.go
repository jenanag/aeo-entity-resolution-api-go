package domain

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestResolutionNormalizationAndConfidence(t *testing.T) {
	if NormalizeResolution(" MATCH ") != ResolutionMatch {
		t.Fatal("expected match normalization")
	}
	if NormalizeResolution("brand") != ResolutionUncertain {
		t.Fatal("unknown resolution should fall back to uncertain")
	}
	if !IsAllowedResolution(ResolutionNoMatch) || IsAllowedResolution("brand") {
		t.Fatal("allowed resolution check failed")
	}

	low := -0.5
	high := 1.5
	mid := 0.42
	if got := NormalizeConfidence(&low); got == nil || *got != 0 {
		t.Fatalf("low clamp failed: %#v", got)
	}
	if got := NormalizeConfidence(&high); got == nil || *got != 1 {
		t.Fatalf("high clamp failed: %#v", got)
	}
	if got := NormalizeConfidence(&mid); got == nil || *got != mid {
		t.Fatalf("mid confidence changed: %#v", got)
	}
	if NormalizeConfidence(nil) != nil {
		t.Fatal("nil confidence should remain nil")
	}
}

func TestAppErrorAndStatusHelpers(t *testing.T) {
	base := NewError(CodeInvalidProvider, "bad provider", errors.New("boom"))
	if !strings.Contains(base.Error(), CodeInvalidProvider) || !errors.Is(base.Unwrap(), base.Err) {
		t.Fatalf("unexpected app error behavior: %v", base)
	}
	if (&AppError{Code: CodeInternalError}).Error() != CodeInternalError+": " {
		t.Fatal("unexpected app error without wrapped error")
	}
	var nilErr *AppError
	if nilErr.Error() != "" {
		t.Fatal("nil AppError should produce empty string")
	}

	debug := &DebugInfo{ProviderRawResponse: "raw", ProviderRequestPayload: "payload", DurationMS: 9}
	providerErr := NewProviderDebugError(CodeMalformedProviderResponse, "bad", errors.New("parse"), debug)
	if ProviderRawResponse(providerErr) != "raw" {
		t.Fatal("raw response missing")
	}
	info := ProviderDebugInfo(providerErr)
	if info == nil || info.ProviderRequestPayload != "payload" || info.DurationMS != 9 {
		t.Fatalf("debug info missing: %#v", info)
	}
	if ProviderRawResponse(errors.New("plain")) != "" || ProviderDebugInfo(errors.New("plain")) != nil {
		t.Fatal("plain errors should not expose provider debug")
	}
	metaOnly := &AppError{Code: CodeProviderUnavailable, Metadata: ProviderMetadata{RawResponse: "meta", Duration: time.Millisecond}}
	if ProviderRawResponse(metaOnly) != "meta" || ProviderDebugInfo(metaOnly).DurationMS != 1 {
		t.Fatal("metadata fallback failed")
	}

	statuses := map[string]int{
		CodeValidationError:           http.StatusBadRequest,
		CodeInvalidProvider:           http.StatusBadRequest,
		CodeProviderUnavailable:       http.StatusBadGateway,
		CodeMalformedProviderResponse: http.StatusBadGateway,
		CodeProviderTimeout:           http.StatusGatewayTimeout,
		CodeInternalError:             http.StatusInternalServerError,
	}
	for code, want := range statuses {
		if got := HTTPStatusForCode(code); got != want {
			t.Fatalf("status %s got %d want %d", code, got, want)
		}
	}
	if ErrorCode(context.DeadlineExceeded) != CodeProviderTimeout || ErrorCode(errors.New("plain")) != CodeInternalError || ErrorCode(providerErr) != CodeMalformedProviderResponse {
		t.Fatal("error code mapping failed")
	}
}
