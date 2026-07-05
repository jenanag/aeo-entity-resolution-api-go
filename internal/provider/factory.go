package provider

import (
	"net/http"
	"strings"

	"aeo-entity-resolution-api-go/internal/domain"
	"aeo-entity-resolution-api-go/internal/provider/openai"
)

type Factory struct {
	httpClient *http.Client
}

func NewFactory(httpClient *http.Client) *Factory {
	return &Factory{httpClient: httpClient}
}

func (f *Factory) NewResolver(providerName string) (domain.Resolver, error) {
	switch strings.ToLower(strings.TrimSpace(providerName)) {
	case "openai":
		return openai.NewOpenAIProvider(f.httpClient), nil
	default:
		return nil, domain.NewError(domain.CodeInvalidProvider, "unsupported provider", nil)
	}
}
