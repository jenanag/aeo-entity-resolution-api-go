package provider

import (
	"testing"

	"aeo-entity-resolution-api-go/internal/domain"
)

func TestFactoryNewResolver(t *testing.T) {
	factory := NewFactory(nil)
	if resolver, err := factory.NewResolver(" OpenAI "); err != nil || resolver == nil {
		t.Fatalf("expected resolver, got %v", err)
	}
	if _, err := factory.NewResolver("other"); err == nil || domain.ErrorCode(err) != domain.CodeInvalidProvider {
		t.Fatalf("expected invalid provider, got %v", err)
	}
}
