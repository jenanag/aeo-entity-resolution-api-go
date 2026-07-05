package domain

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const (
	CodeValidationError           = "validation_error"
	CodeInvalidProvider           = "invalid_provider"
	CodeProviderUnavailable       = "provider_unavailable"
	CodeProviderTimeout           = "provider_timeout"
	CodeMalformedProviderResponse = "malformed_provider_response"
	CodeInternalError             = "internal_error"
)

// ResolveRequest is the domain request. Optional fields are pointers so nil means not provided.
type ResolveRequest struct {
	Provider          string  `json:"provider" validate:"required"`
	Model             string  `json:"model" validate:"required"`
	APIKey            string  `json:"api_key" validate:"required"`
	Entity            string  `json:"entity" validate:"required"`
	EntityDescription *string `json:"entity_description,omitempty" validate:"omitempty,trimmed_required"`
	MatchedTerm       string  `json:"matched_term" validate:"required"`
	Context           string  `json:"context" validate:"required"`
	Language          *string `json:"language,omitempty" validate:"omitempty,iso639_1_basic"`
	Debug             bool    `json:"debug,omitempty"`
}

const (
	ResolutionMatch     = "match"
	ResolutionNoMatch   = "no_match"
	ResolutionUncertain = "uncertain"
)

var allowedResolutions = map[string]struct{}{
	ResolutionMatch:     {},
	ResolutionNoMatch:   {},
	ResolutionUncertain: {},
}

type EntityResolutionResult struct {
	MatchedTerm string   `json:"matched_term"`
	Resolution  string   `json:"resolution"`
	Confidence  *float64 `json:"confidence"`
	Reasoning   string   `json:"reasoning"`
}

type ResolveResponse struct {
	EntityResolutionResult
	Debug *DebugInfo `json:"debug,omitempty"`
}

func NormalizeResolution(resolution string) string {
	value := strings.ToLower(strings.TrimSpace(resolution))
	if _, ok := allowedResolutions[value]; ok {
		return value
	}
	return ResolutionUncertain
}

func IsAllowedResolution(resolution string) bool {
	_, ok := allowedResolutions[resolution]
	return ok
}

func NormalizeConfidence(confidence *float64) *float64 {
	if confidence == nil {
		return nil
	}
	value := *confidence
	if value < 0 {
		value = 0
	} else if value > 1 {
		value = 1
	}
	return &value
}

type DebugInfo struct {
	ProviderRawResponse    string `json:"provider_raw_response,omitempty"`
	ProviderRequestPayload string `json:"provider_request_payload,omitempty"`
	DurationMS             int64  `json:"duration_ms"`
}

type ErrorResponse struct {
	Code                string     `json:"code"`
	Message             string     `json:"message"`
	ProviderRawResponse string     `json:"provider_raw_response,omitempty"`
	Debug               *DebugInfo `json:"debug,omitempty"`
}

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ValidationErrorResponse struct {
	Code    string       `json:"code"`
	Message string       `json:"message"`
	Fields  []FieldError `json:"fields,omitempty"`
}

type ProviderMetadata struct {
	RawResponse    string
	RequestPayload string
	Duration       time.Duration
}

type AppError struct {
	Code                string
	Message             string
	Err                 error
	ProviderRawResponse string
	Metadata            ProviderMetadata
}

func (e *AppError) Error() string {
	if e == nil {
		return ""
	}
	if e.Err != nil {
		return fmt.Sprintf("%s: %s", e.Code, e.Err.Error())
	}
	return e.Code + ": " + e.Message
}

func (e *AppError) Unwrap() error { return e.Err }

func NewError(code, message string, err error) *AppError {
	return &AppError{Code: code, Message: message, Err: err}
}

func NewProviderDebugError(code, message string, err error, debug *DebugInfo) *AppError {
	appErr := &AppError{Code: code, Message: message, Err: err}
	if debug != nil {
		appErr.ProviderRawResponse = debug.ProviderRawResponse
		appErr.Metadata = ProviderMetadata{RawResponse: debug.ProviderRawResponse, RequestPayload: debug.ProviderRequestPayload, Duration: time.Duration(debug.DurationMS) * time.Millisecond}
	}
	return appErr
}

func ProviderRawResponse(err error) string {
	var appErr *AppError
	if errors.As(err, &appErr) {
		if appErr.ProviderRawResponse != "" {
			return appErr.ProviderRawResponse
		}
		return appErr.Metadata.RawResponse
	}
	return ""
}

func ProviderDebugInfo(err error) *DebugInfo {
	var appErr *AppError
	if errors.As(err, &appErr) {
		meta := appErr.Metadata
		if meta.RawResponse != "" || meta.RequestPayload != "" || meta.Duration > 0 {
			return &DebugInfo{ProviderRawResponse: meta.RawResponse, ProviderRequestPayload: meta.RequestPayload, DurationMS: meta.Duration.Milliseconds()}
		}
	}
	return nil
}

func HTTPStatusForCode(code string) int {
	switch code {
	case CodeValidationError, CodeInvalidProvider:
		return http.StatusBadRequest
	case CodeProviderUnavailable, CodeMalformedProviderResponse:
		return http.StatusBadGateway
	case CodeProviderTimeout:
		return http.StatusGatewayTimeout
	default:
		return http.StatusInternalServerError
	}
}

func ErrorCode(err error) string {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return CodeProviderTimeout
	}
	return CodeInternalError
}

type Resolver interface {
	Resolve(ctx context.Context, req ResolveRequest) (*ResolveResponse, error)
}

type ResolverFactory interface {
	NewResolver(provider string) (Resolver, error)
}
