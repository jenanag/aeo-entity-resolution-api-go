package openai

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"aeo-entity-resolution-api-go/internal/domain"
	"aeo-entity-resolution-api-go/internal/provider/common"

	openai "github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"github.com/openai/openai-go/responses"
)

const defaultBaseURL = "https://api.openai.com/v1"

type OpenAIProvider struct {
	httpClient *http.Client
	baseURL    string
}

func NewOpenAIProvider(httpClient *http.Client) *OpenAIProvider {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &OpenAIProvider{httpClient: httpClient, baseURL: defaultBaseURL}
}

func NewOpenAIProviderWithBaseURL(httpClient *http.Client, baseURL string) *OpenAIProvider {
	provider := NewOpenAIProvider(httpClient)
	if baseURL != "" {
		provider.baseURL = baseURL
	}
	return provider
}

func (p *OpenAIProvider) Resolve(ctx context.Context, req domain.ResolveRequest) (*domain.ResolveResponse, error) {
	var rawResponseBody string
	client := openai.NewClient(
		option.WithAPIKey(req.APIKey),
		option.WithBaseURL(p.baseURL),
		option.WithHTTPClient(p.httpClient),
		option.WithMaxRetries(0),
		option.WithMiddleware(captureRawResponseBody(&rawResponseBody)),
	)

	params := responseParams(req)
	debug := &domain.DebugInfo{ProviderRequestPayload: providerRequestPayload(req)}

	started := time.Now()
	result, err := client.Responses.New(ctx, params)
	debug.DurationMS = time.Since(started).Milliseconds()
	debug.ProviderRawResponse = rawResponseBody
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, domain.NewProviderDebugError(domain.CodeProviderTimeout, "provider request timed out", ctx.Err(), debug)
		}
		return nil, domain.NewProviderDebugError(domain.CodeProviderUnavailable, "provider request failed", err, debug)
	}

	resolution, err := common.ParseProviderResponse(req.MatchedTerm, result.OutputText())
	if err != nil {
		return nil, domain.NewProviderDebugError(domain.CodeMalformedProviderResponse, "provider response could not be parsed", err, debug)
	}

	return &domain.ResolveResponse{EntityResolutionResult: resolution, Debug: debug}, nil
}

func responseParams(req domain.ResolveRequest) responses.ResponseNewParams {
	return responses.ResponseNewParams{
		Input:        responses.ResponseNewParamsInputUnion{OfString: openai.String(common.BuildUserInput(req))},
		Instructions: openai.String(common.SystemInstructions()),
		Model:        req.Model,
		Store:        openai.Bool(false),
		Text: responses.ResponseTextConfigParam{
			Format: responses.ResponseFormatTextConfigParamOfJSONSchema(common.ResponseSchemaName, common.ResponseSchema()),
		},
	}
}

func providerRequestPayload(req domain.ResolveRequest) string {
	payload := map[string]any{
		"input":        common.BuildRedactedUserInput(req),
		"instructions": common.SystemInstructions(),
		"model":        req.Model,
		"store":        false,
		"text": map[string]any{
			"format": map[string]any{
				"type":   "json_schema",
				"name":   common.ResponseSchemaName,
				"schema": common.ResponseSchema(),
			},
		},
	}
	// api_key is used only as an Authorization header by the SDK. It is explicitly
	// excluded from this redacted debug payload and must never be added here.
	body, err := json.Marshal(payload)
	if err != nil {
		return ""
	}
	return string(body)
}

func captureRawResponseBody(raw *string) option.Middleware {
	return func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		resp, err := next(req)
		if err != nil {
			return resp, err
		}
		return common.CaptureResponseBody(resp, raw)
	}
}
