// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Lanka Software Foundation

// Package query answers consumer GraphQL queries. Its Service prepares each
// query with the federator, plans every step that answers it, and runs the plan:
// the policy decides whether the application may read the fields it reads, the
// data owner's consent is obtained when the decision requires it, and the
// providers are asked and their responses merged.
//
// Access control is planned after preparing because its inputs come from
// preparing: the policy needs the fields of the federator's plan, and consent
// needs the data owner's ID from the normalized operation.
package query

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/openndx/openndx/internal/monitoring"
	"github.com/openndx/openndx/internal/oe/auth"
	"github.com/openndx/openndx/internal/oe/federator"
	"github.com/openndx/openndx/internal/oe/pkg/graphql"
	"github.com/openndx/openndx/internal/oe/plan"
)

// Federator prepares queries, and sends and merges the fetches of their plans.
// *federator.Federator is one.
type Federator interface {
	// Prepare plans request, or returns the error response for a query it
	// can't plan.
	Prepare(ctx context.Context, request graphql.Request) (*federator.Plan, *graphql.Response)
	plan.Federator
}

// Auditor records the queries a Service receives.
type Auditor interface {
	RequestReceived(ctx context.Context, appID, query string)
}

// Service answers consumer queries. Build one with NewService.
type Service struct {
	federator Federator
	executor  *plan.Executor
	auditor   Auditor
}

// NewService returns a Service that prepares, fetches and merges queries with f,
// decides access with p and obtains consent with c. Each of them audits its own
// calls; auditor records the queries received, and a nil auditor records nothing.
func NewService(f Federator, p plan.Authorizer, c plan.ConsentObtainer, auditor Auditor) (*Service, error) {
	switch {
	case f == nil:
		return nil, errors.New("fatal configuration error: a federator is required")
	case p == nil:
		return nil, errors.New("fatal configuration error: a policy is required (policy.AllowAll when no PDP is configured)")
	case c == nil:
		return nil, errors.New("fatal configuration error: a consent step is required (consent.NotConfigured when no Consent Engine is configured)")
	}
	if auditor == nil {
		auditor = noopAuditor{}
	}
	return &Service{federator: f, executor: plan.NewExecutor(p, c, f), auditor: auditor}, nil
}

// Answer answers request for consumer: it prepares the query, plans the steps
// that answer it and runs them. A query rejected at any step gets an error
// response.
func (s *Service) Answer(ctx context.Context, consumer *auth.ConsumerAssertion, request graphql.Request) graphql.Response {
	// Every audit event and outbound request for the query carries one trace ID.
	// No middleware sets it, so Answer starts it unless ctx already has one.
	if monitoring.GetTraceIDFromContext(ctx) == "" {
		ctx = monitoring.WithTraceID(ctx, uuid.New().String())
	}

	appID := consumer.ApplicationID
	s.auditor.RequestReceived(ctx, appID, request.Query)

	prepared, rejected := s.federator.Prepare(ctx, request)
	if rejected != nil {
		return *rejected
	}

	response, err := s.executor.Run(ctx, appID, plan.Build(prepared))
	if err != nil {
		return errorResponseFor(ctx, err)
	}
	return response
}

type noopAuditor struct{}

func (noopAuditor) RequestReceived(context.Context, string, string) {}
