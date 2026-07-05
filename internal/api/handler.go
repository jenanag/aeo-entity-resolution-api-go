package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"aeo-entity-resolution-api-go/internal/domain"
)

type UseCase interface {
	ResolveEntity(ctx context.Context, req domain.ResolveRequest) (*domain.ResolveResponse, error)
}

type Handler struct {
	service      UseCase
	validator    *RequestValidator
	logger       *slog.Logger
	maxBodyBytes int64
	ready        bool
}

func NewHandler(svc UseCase, validator *RequestValidator, logger *slog.Logger, maxBodyBytes int64, ready bool) *Handler {
	return &Handler{service: svc, validator: validator, logger: logger, maxBodyBytes: maxBodyBytes, ready: ready}
}

// ResolveEntity godoc
// @Summary Resolve entity mention
// @Description Determine whether a single candidate mention genuinely refers to the specified entity, given its surrounding context.
// @Tags entities
// @Accept json
// @Produce json
// @Param request body ResolveEntityRequestDTO true "Request"
// @Success 200 {object} ResolveEntityResponseDTO
// @Failure 400 {object} domain.ValidationErrorResponse
// @Failure 502 {object} domain.ErrorResponse
// @Failure 504 {object} domain.ErrorResponse
// @Failure 500 {object} domain.ErrorResponse
// @Router /api/v1/resolve-entity [post]
func (h *Handler) ResolveEntity(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	var dto ResolveEntityRequestDTO
	debug := false
	requestID := RequestIDFromContext(r.Context())

	limited := http.MaxBytesReader(w, r.Body, h.maxBodyBytes)
	decoder := json.NewDecoder(limited)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&dto); err != nil {
		h.logger.ErrorContext(r.Context(), "entity resolution failed", "request_id", requestID, "provider", "", "model", "", "resolved", false, "duration_ms", time.Since(started).Milliseconds(), "error_type", domain.CodeValidationError)
		writeValidationError(w, http.StatusBadRequest, validationDecodeMessage(err), nil)
		return
	}
	debug = dto.Debug
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		h.logger.ErrorContext(r.Context(), "entity resolution failed", "request_id", requestID, "provider", dto.Provider, "model", dto.Model, "resolved", false, "duration_ms", time.Since(started).Milliseconds(), "error_type", domain.CodeValidationError)
		writeValidationError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	if fields := h.validator.Validate(dto); len(fields) > 0 {
		h.logAndWriteValidationError(w, r, started, dto.Provider, dto.Model, fields)
		return
	}

	resp, err := h.service.ResolveEntity(r.Context(), dto.toDomain())
	if err != nil {
		h.handleError(w, r, err, debug, started, dto.Provider, dto.Model)
		return
	}

	attrs := []any{"request_id", requestID, "provider", dto.Provider, "model", dto.Model, "resolved", true, "duration_ms", time.Since(started).Milliseconds()}
	if debug && resp.Debug != nil {
		attrs = append(attrs, "debug", resp.Debug)
	}
	h.logger.InfoContext(r.Context(), "entity resolution completed", attrs...)
	writeJSON(w, http.StatusOK, fromDomain(resp, debug))
}

// Live godoc
// @Summary Liveness check
// @Tags health
// @Produce json
// @Success 200 {object} map[string]string
// @Router /live [get]
func (h *Handler) Live(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// Ready godoc
// @Summary Readiness check
// @Tags health
// @Produce json
// @Success 200 {object} map[string]string
// @Failure 503 {object} domain.ErrorResponse
// @Router /ready [get]
func (h *Handler) Ready(w http.ResponseWriter, r *http.Request) {
	if !h.ready {
		writeJSON(w, http.StatusServiceUnavailable, domain.ErrorResponse{Code: domain.CodeInternalError, Message: "service not ready"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

// Health godoc
// @Summary Health check
// @Tags health
// @Produce json
// @Success 200 {object} map[string]string
// @Router /health [get]
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "healthy"})
}

func validationDecodeMessage(err error) string {
	if strings.Contains(err.Error(), "http: request body too large") {
		return "request body too large"
	}
	if strings.Contains(err.Error(), "cannot unmarshal") && strings.Contains(err.Error(), "bool") {
		return "debug must be a boolean"
	}
	return "invalid JSON request body"
}

func (h *Handler) logAndWriteValidationError(w http.ResponseWriter, r *http.Request, started time.Time, providerName, model string, fields []domain.FieldError) {
	message := "validation failed"
	if len(fields) > 0 {
		message = fields[0].Message
	}
	h.logger.ErrorContext(r.Context(), "entity resolution failed", "request_id", RequestIDFromContext(r.Context()), "provider", providerName, "model", model, "resolved", false, "duration_ms", time.Since(started).Milliseconds(), "error_type", domain.CodeValidationError)
	writeValidationError(w, http.StatusBadRequest, message, fields)
}

func writeValidationError(w http.ResponseWriter, status int, message string, fields []domain.FieldError) {
	writeJSON(w, status, domain.ValidationErrorResponse{Code: domain.CodeValidationError, Message: message, Fields: fields})
}

func (h *Handler) handleError(w http.ResponseWriter, r *http.Request, err error, debug bool, started time.Time, providerName, model string) {
	code := domain.ErrorCode(err)
	attrs := []any{"request_id", RequestIDFromContext(r.Context()), "provider", providerName, "model", model, "resolved", false, "duration_ms", time.Since(started).Milliseconds(), "error_type", code}
	if code == domain.CodeMalformedProviderResponse || code == domain.CodeProviderUnavailable {
		if debug {
			attrs = append(attrs, "debug", debugInfoForError(err))
		} else if raw := rawProviderResponseForError(providerName, code, err); raw != "" {
			attrs = append(attrs, "provider_raw_response", raw)
		}
	}
	h.logger.ErrorContext(r.Context(), "entity resolution failed", attrs...)
	writeAppError(w, providerName, err, debug)
}

func writeAppError(w http.ResponseWriter, provider string, err error, debugRequested bool) {
	code := domain.ErrorCode(err)
	message := "internal error"
	var appErr *domain.AppError
	if errors.As(err, &appErr) && appErr.Message != "" {
		message = appErr.Message
	} else if code != domain.CodeInternalError {
		message = defaultMessage(code)
	}
	resp := domain.ErrorResponse{Code: code, Message: message}
	if debugRequested {
		resp.Debug = debugInfoForError(err)
	} else {
		resp.ProviderRawResponse = rawProviderResponseForError(provider, code, err)
	}
	writeJSON(w, domain.HTTPStatusForCode(code), resp)
}

func debugInfoForError(err error) *domain.DebugInfo {
	debug := domain.ProviderDebugInfo(err)
	if debug != nil {
		return debug
	}
	if raw := domain.ProviderRawResponse(err); raw != "" {
		return &domain.DebugInfo{ProviderRawResponse: raw}
	}
	return nil
}

func rawProviderResponseForError(provider, code string, err error) string {
	if provider != "openai" {
		return ""
	}
	switch code {
	case domain.CodeMalformedProviderResponse, domain.CodeProviderUnavailable:
		return domain.ProviderRawResponse(err)
	default:
		return ""
	}
}

func defaultMessage(code string) string {
	switch code {
	case domain.CodeValidationError:
		return "validation failed"
	case domain.CodeInvalidProvider:
		return "unsupported provider"
	case domain.CodeProviderUnavailable:
		return "provider unavailable"
	case domain.CodeProviderTimeout:
		return "provider request timed out"
	case domain.CodeMalformedProviderResponse:
		return "provider response could not be parsed"
	default:
		return "internal server error"
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
