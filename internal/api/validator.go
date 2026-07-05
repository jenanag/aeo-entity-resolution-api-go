package api

import (
	"fmt"
	"regexp"
	"strings"

	"aeo-entity-resolution-api-go/internal/domain"

	"github.com/go-playground/validator/v10"
)

var iso639Re = regexp.MustCompile(`^[a-z]{2}$`)

type RequestValidator struct {
	validator *validator.Validate
}

func NewRequestValidator() (*RequestValidator, error) {
	v := validator.New(validator.WithRequiredStructEnabled())
	if err := v.RegisterValidation("iso639_1_basic", func(fl validator.FieldLevel) bool {
		return iso639Re.MatchString(fl.Field().String())
	}); err != nil {
		return nil, err
	}
	if err := v.RegisterValidation("trimmed_required", func(fl validator.FieldLevel) bool {
		return strings.TrimSpace(fl.Field().String()) != ""
	}); err != nil {
		return nil, err
	}
	return &RequestValidator{validator: v}, nil
}

func (rv *RequestValidator) Validate(req ResolveEntityRequestDTO) []domain.FieldError {
	for _, field := range []struct {
		name  string
		value string
	}{
		{"provider", req.Provider},
		{"model", req.Model},
		{"api_key", req.APIKey},
		{"entity", req.Entity},
		{"matched_term", req.MatchedTerm},
		{"context", req.Context},
	} {
		if strings.TrimSpace(field.value) == "" {
			return []domain.FieldError{{Field: field.name, Message: fmt.Sprintf("%s is required", field.name)}}
		}
	}
	if req.EntityDescription != nil && strings.TrimSpace(*req.EntityDescription) == "" {
		return []domain.FieldError{{Field: "entity_description", Message: "entity_description is required"}}
	}
	if !strings.Contains(strings.ToLower(req.Context), strings.ToLower(req.MatchedTerm)) {
		return []domain.FieldError{{Field: "context", Message: "context must contain matched_term"}}
	}
	if err := rv.validator.Struct(req); err != nil {
		var fields []domain.FieldError
		for _, fieldErr := range err.(validator.ValidationErrors) {
			field := jsonFieldName(fieldErr.StructField())
			fields = append(fields, domain.FieldError{Field: field, Message: validationFieldMessage(field, fieldErr)})
		}
		return fields
	}
	return nil
}

func jsonFieldName(structField string) string {
	switch structField {
	case "APIKey":
		return "api_key"
	case "EntityDescription":
		return "entity_description"
	case "MatchedTerm":
		return "matched_term"
	case "Context":
		return "context"
	default:
		var b strings.Builder
		for i, r := range structField {
			if i > 0 && r >= 'A' && r <= 'Z' {
				b.WriteByte('_')
			}
			b.WriteRune(r)
		}
		return strings.ToLower(b.String())
	}
}

func validationFieldMessage(field string, err validator.FieldError) string {
	switch err.Tag() {
	case "required", "trimmed_required":
		return fmt.Sprintf("%s is required", field)
	case "gt":
		return fmt.Sprintf("%s must be greater than %s", field, err.Param())
	case "iso639_1_basic":
		return fmt.Sprintf("%s must be ISO 639-1", field)
	default:
		return fmt.Sprintf("%s is invalid", field)
	}
}
