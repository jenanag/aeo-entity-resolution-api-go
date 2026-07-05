package service

import (
	"context"
	"time"

	"aeo-entity-resolution-api-go/internal/domain"
)

type ProviderFactory interface {
	NewResolver(provider string) (domain.Resolver, error)
}

type EntityResolutionService struct {
	factory     ProviderFactory
	callTimeout time.Duration
}

func NewEntityResolutionService(factory ProviderFactory, callTimeout time.Duration) *EntityResolutionService {
	return &EntityResolutionService{factory: factory, callTimeout: callTimeout}
}

func (s *EntityResolutionService) ResolveEntity(ctx context.Context, req domain.ResolveRequest) (*domain.ResolveResponse, error) {
	provider, err := s.factory.NewResolver(req.Provider)
	if err != nil {
		return nil, err
	}

	callCtx, cancel := context.WithTimeout(ctx, s.callTimeout)
	defer cancel()

	resp, err := provider.Resolve(callCtx, req)
	if err != nil {
		if callCtx.Err() == context.DeadlineExceeded && domain.ErrorCode(err) != domain.CodeProviderTimeout {
			return nil, domain.NewError(domain.CodeProviderTimeout, "provider call timed out", context.DeadlineExceeded)
		}
		return nil, err
	}
	return resp, nil
}
