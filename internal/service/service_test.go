package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"aeo-entity-resolution-api-go/internal/domain"
)

type fakeFactory struct {
	resolver domain.Resolver
	err      error
	provider string
}

func (f *fakeFactory) NewResolver(provider string) (domain.Resolver, error) {
	f.provider = provider
	if f.err != nil {
		return nil, f.err
	}
	return f.resolver, nil
}

type fakeResolver struct {
	resp *domain.ResolveResponse
	err  error
	wait time.Duration
}

func (r fakeResolver) Resolve(ctx context.Context, _ domain.ResolveRequest) (*domain.ResolveResponse, error) {
	if r.wait > 0 {
		select {
		case <-time.After(r.wait):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if r.err != nil {
		return nil, r.err
	}
	return r.resp, nil
}

func TestEntityResolutionServiceResolveSuccess(t *testing.T) {
	resp := &domain.ResolveResponse{EntityResolutionResult: domain.EntityResolutionResult{Resolution: domain.ResolutionMatch}}
	factory := &fakeFactory{resolver: fakeResolver{resp: resp}}
	svc := NewEntityResolutionService(factory, time.Second)
	got, err := svc.ResolveEntity(context.Background(), domain.ResolveRequest{Provider: "openai"})
	if err != nil || got != resp || factory.provider != "openai" {
		t.Fatalf("unexpected got=%#v err=%v provider=%s", got, err, factory.provider)
	}
}

func TestEntityResolutionServiceErrors(t *testing.T) {
	factoryErr := domain.NewError(domain.CodeInvalidProvider, "unsupported", nil)
	svc := NewEntityResolutionService(&fakeFactory{err: factoryErr}, time.Second)
	if _, err := svc.ResolveEntity(context.Background(), domain.ResolveRequest{Provider: "bad"}); err == nil || domain.ErrorCode(err) != domain.CodeInvalidProvider {
		t.Fatalf("expected factory error, got %v", err)
	}

	providerErr := domain.NewError(domain.CodeProviderUnavailable, "down", errors.New("down"))
	svc = NewEntityResolutionService(&fakeFactory{resolver: fakeResolver{err: providerErr}}, time.Second)
	if _, err := svc.ResolveEntity(context.Background(), domain.ResolveRequest{Provider: "openai"}); err == nil || domain.ErrorCode(err) != domain.CodeProviderUnavailable {
		t.Fatalf("expected provider error, got %v", err)
	}
}

func TestEntityResolutionServiceTimeout(t *testing.T) {
	svc := NewEntityResolutionService(&fakeFactory{resolver: fakeResolver{wait: 50 * time.Millisecond}}, time.Millisecond)
	_, err := svc.ResolveEntity(context.Background(), domain.ResolveRequest{Provider: "openai"})
	if err == nil || domain.ErrorCode(err) != domain.CodeProviderTimeout {
		t.Fatalf("expected timeout, got %v", err)
	}
}
