// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Lanka Software Foundation

package plan

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/openndx/openndx/internal/oe/consent"
	"github.com/openndx/openndx/internal/oe/federator"
	"github.com/openndx/openndx/internal/oe/pkg/graphql"
	"github.com/openndx/openndx/internal/oe/policy"
)

// Authorizer decides whether an application may read provider fields.
// *policy.Service asks the PDP; policy.AllowAll stands in when there is none.
type Authorizer interface {
	Decide(ctx context.Context, appID string, fields []policy.RequiredField) (policy.Decision, error)
}

// ConsentObtainer obtains a data owner's consent for an application to read
// fields. *consent.Service asks the Consent Engine; consent.NotConfigured stands
// in when there is none.
type ConsentObtainer interface {
	Obtain(ctx context.Context, appID string, query consent.Query, fields []consent.ConsentField) (consent.Outcome, error)
}

// Federator sends a federator plan's fetches and merges their results.
// *federator.Federator is one.
type Federator interface {
	Fetch(ctx context.Context, appID string, fetch *federator.Fetch) federator.FetchResult
	Merge(ctx context.Context, plan *federator.Plan, results map[*federator.Fetch]federator.FetchResult) graphql.Response
}

// StepError reports the node whose step rejected the query, and why.
type StepError struct {
	Node Node
	Err  error
}

func (e *StepError) Error() string {
	return fmt.Sprintf("plan node %d (%T): %v", e.Node.ID(), e.Node, e.Err)
}

func (e *StepError) Unwrap() error { return e.Err }

// NotApprovedError reports that the data owner hasn't consented: the consent is
// pending, rejected, expired or revoked.
type NotApprovedError struct {
	Outcome consent.Outcome
}

func (e *NotApprovedError) Error() string {
	return fmt.Sprintf("consent not approved: %s", e.Outcome.Status)
}

// errStuck reports a plan whose remaining nodes depend on nodes that never run.
// Build doesn't make one.
var errStuck = errors.New("plan has nodes whose dependencies never finish")

// Executor runs plans. Build one with NewExecutor.
type Executor struct {
	authorizer Authorizer
	consent    ConsentObtainer
	federator  Federator
}

// NewExecutor returns an Executor that runs Authorize nodes with a, Consent
// nodes with c, and Fetch and Merge nodes with f.
func NewExecutor(a Authorizer, c ConsentObtainer, f Federator) *Executor {
	return &Executor{authorizer: a, consent: c, federator: f}
}

// Run runs p for appID and returns the response its Merge node builds. It runs
// p in waves: each wave is every node whose dependencies have finished, and the
// nodes of a wave run concurrently.
//
// A step that rejects the query stops the run: Run returns a *StepError, and
// the nodes still running in its wave are cancelled. A provider that fails a
// fetch doesn't stop it; the response reports that fetch's fields as null.
func (e *Executor) Run(ctx context.Context, appID string, p *Plan) (graphql.Response, error) {
	r := &run{
		executor: e,
		appID:    appID,
		plan:     p,
		results:  map[*federator.Fetch]federator.FetchResult{},
	}
	done := map[NodeID]bool{}
	remaining := p.nodes
	for len(remaining) > 0 {
		var wave, waiting []Node
		for _, n := range remaining {
			if finished(n, done) {
				wave = append(wave, n)
			} else {
				waiting = append(waiting, n)
			}
		}
		if len(wave) == 0 {
			return graphql.Response{}, errStuck
		}
		if err := r.wave(ctx, wave); err != nil {
			return graphql.Response{}, err
		}
		for _, n := range wave {
			done[n.ID()] = true
		}
		remaining = waiting
	}
	return r.response, nil
}

// finished reports whether every node n depends on is done.
func finished(n Node, done map[NodeID]bool) bool {
	for _, id := range n.DependsOn() {
		if !done[id] {
			return false
		}
	}
	return true
}

// run is the state of one Run. Each wave reads only what earlier waves wrote,
// so only the fetch results, which the nodes of one wave write together, need mu.
type run struct {
	executor *Executor
	appID    string
	plan     *Plan

	decision policy.Decision

	mu      sync.Mutex
	results map[*federator.Fetch]federator.FetchResult

	response graphql.Response
}

// wave runs nodes and returns the first of their errors, in plan order.
func (r *run) wave(ctx context.Context, nodes []Node) error {
	// A node alone runs on the caller's goroutine, so a panic in it reaches the
	// handler's recovery.
	if len(nodes) == 1 {
		return r.step(ctx, nodes[0])
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	errs := make([]error, len(nodes))
	var wg sync.WaitGroup
	for i, n := range nodes {
		wg.Go(func() {
			if err := r.step(ctx, n); err != nil {
				errs[i] = err
				cancel()
			}
		})
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

// step runs node n.
func (r *run) step(ctx context.Context, n Node) error {
	e := r.executor
	switch n := n.(type) {
	case *Authorize:
		decision, err := e.authorizer.Decide(ctx, r.appID, n.Fields)
		if err != nil {
			return &StepError{Node: n, Err: err}
		}
		r.decision = decision
	case *Consent:
		if !r.decision.ConsentRequired() {
			return nil
		}
		outcome, err := e.consent.Obtain(ctx, r.appID, n.Owner, consentFields(r.decision.ConsentRequiredFields))
		if err != nil {
			return &StepError{Node: n, Err: err}
		}
		if !outcome.Approved() {
			return &StepError{Node: n, Err: &NotApprovedError{Outcome: outcome}}
		}
	case *Fetch:
		result := e.federator.Fetch(ctx, r.appID, n.Fetch)
		r.mu.Lock()
		r.results[n.Fetch] = result
		r.mu.Unlock()
	case *Merge:
		r.response = e.federator.Merge(ctx, r.plan.federated, r.results)
	default:
		return fmt.Errorf("plan node %d has unknown type %T", n.ID(), n)
	}
	return nil
}

// consentFields returns the fields the policy decision requires consent to, as
// the Consent Engine names them. A field without an owner belongs to the citizen.
func consentFields(fields []policy.ConsentRequiredField) []consent.ConsentField {
	out := make([]consent.ConsentField, len(fields))
	for i, field := range fields {
		out[i] = consent.ConsentField{
			FieldName:   field.FieldName,
			SchemaID:    field.SchemaID,
			DisplayName: field.DisplayName,
			Description: field.Description,
			Owner:       consent.OwnerCitizen,
		}
		if field.Owner != nil {
			out[i].Owner = consent.OwnerType(*field.Owner)
		}
	}
	return out
}
