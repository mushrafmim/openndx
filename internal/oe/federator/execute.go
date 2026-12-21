// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Lanka Software Foundation

package federator

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/openndx/openndx/internal/oe/pkg/graphql"
)

// FetchResult is the outcome of one fetch: the provider's response, or the error
// that stopped it. A failed fetch doesn't fail the query: Merge reports the
// fields it serves as null, with an error.
type FetchResult struct {
	response graphql.Response
	err      error
}

// Fetch sends fetch, one of the Fetches of a Plan, to its provider and returns
// the result. The provider call is audited as made for appID. It is safe to call
// concurrently for different fetches.
func (f *Federator) Fetch(ctx context.Context, appID string, fetch *Fetch) FetchResult {
	client, ok := f.providers.Get(fetch.schemaID)
	if !ok {
		slog.InfoContext(ctx, "Provider not found", "Schema ID", fetch.schemaID)
		return FetchResult{err: fmt.Errorf("no provider is configured for schema %s", fetch.schemaID)}
	}

	audit := ProviderFetch{
		ApplicationID:   appID,
		SchemaID:        fetch.schemaID,
		Query:           fetch.query,
		RequestedFields: fetch.fields,
	}
	response, err := client.Execute(ctx, graphql.Request{Query: fetch.query, Variables: fetch.variables})
	if err != nil {
		slog.InfoContext(ctx, "Request failed to the Provider", "Schema ID", fetch.schemaID, "Error", err)
		f.auditor.ProviderFetch(ctx, audit, nil, err)
	} else {
		f.auditor.ProviderFetch(ctx, audit, &response, nil)
	}
	return FetchResult{response: response, err: err}
}

// Merge builds the consumer response for plan from the results of its fetches.
// A plan without fetches is rejected, since it would answer with no data.
func (f *Federator) Merge(ctx context.Context, plan *Plan, results map[*Fetch]FetchResult) graphql.Response {
	if len(plan.fetches) == 0 {
		slog.InfoContext(ctx, "No valid service queries found in the request")
		return createErrorResponse("No valid service queries found in the request", nil)
	}
	return merge(plan.op, plan, results)
}
