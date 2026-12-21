// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Lanka Software Foundation

package federator

import (
	"context"

	"github.com/openndx/openndx/internal/oe/pkg/graphql"
)

// ProviderRegistry looks up the provider that serves a schema.
type ProviderRegistry interface {
	Get(schemaID string) (ProviderClient, bool)
}

// ProviderClient sends a sub-query to one provider.
type ProviderClient interface {
	Execute(ctx context.Context, request graphql.Request) (graphql.Response, error)
}

// ProviderLookup adapts lookup, which returns a concrete client type, to a ProviderRegistry.
func ProviderLookup[C ProviderClient](lookup func(schemaID string) (C, bool)) ProviderRegistry {
	return providerLookup[C](lookup)
}

type providerLookup[C ProviderClient] func(schemaID string) (C, bool)

func (l providerLookup[C]) Get(schemaID string) (ProviderClient, bool) {
	client, ok := l(schemaID)
	if !ok {
		// Avoid returning a typed nil as a non-nil ProviderClient.
		return nil, false
	}
	return client, true
}

// ProviderFetch describes a sub-query sent to a provider, for auditing.
type ProviderFetch struct {
	ApplicationID string
	SchemaID      string
	Query         string
	// RequestedFields are the provider field paths the consumer asked this provider for.
	RequestedFields []string
}

// Auditor records the provider fetches Execute makes.
type Auditor interface {
	ProviderFetch(ctx context.Context, fetch ProviderFetch, resp *graphql.Response, err error)
}

type noopAuditor struct{}

func (noopAuditor) ProviderFetch(context.Context, ProviderFetch, *graphql.Response, error) {}
