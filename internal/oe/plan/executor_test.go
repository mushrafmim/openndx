// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Lanka Software Foundation

package plan

import (
	"context"
	stderrors "errors"
	"sync"
	"testing"
	"time"

	"github.com/openndx/openndx/internal/oe/consent"
	"github.com/openndx/openndx/internal/oe/federator"
	"github.com/openndx/openndx/internal/oe/pkg/graphql"
	"github.com/openndx/openndx/internal/oe/policy"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// steps records the steps a run calls, in order.
type steps struct {
	mu    sync.Mutex
	calls []string
}

func (s *steps) record(call string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls = append(s.calls, call)
}

func (s *steps) recorded() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.calls...)
}

type fakeAuthorizer struct {
	steps    *steps
	decision policy.Decision
	err      error

	appID  string
	fields []policy.RequiredField
}

func (a *fakeAuthorizer) Decide(_ context.Context, appID string, fields []policy.RequiredField) (policy.Decision, error) {
	a.steps.record("authorize")
	a.appID, a.fields = appID, fields
	return a.decision, a.err
}

type fakeConsent struct {
	steps   *steps
	outcome consent.Outcome
	err     error

	query  consent.Query
	fields []consent.ConsentField
}

func (c *fakeConsent) Obtain(_ context.Context, _ string, query consent.Query, fields []consent.ConsentField) (consent.Outcome, error) {
	c.steps.record("consent")
	c.query, c.fields = query, fields
	return c.outcome, c.err
}

// fakeFederator records fetches and merges. When fetched is set, each Fetch
// sends its fetch on it and then waits for release or for ctx to end.
type fakeFederator struct {
	steps   *steps
	fetched chan *federator.Fetch
	release chan struct{}

	merged map[*federator.Fetch]federator.FetchResult
}

func (f *fakeFederator) Fetch(ctx context.Context, _ string, fetch *federator.Fetch) federator.FetchResult {
	f.steps.record("fetch")
	if f.fetched != nil {
		f.fetched <- fetch
		select {
		case <-f.release:
		case <-ctx.Done():
		}
	}
	return federator.FetchResult{}
}

func (f *fakeFederator) Merge(_ context.Context, _ *federator.Plan, results map[*federator.Fetch]federator.FetchResult) graphql.Response {
	f.steps.record("merge")
	f.merged = results
	return graphql.Response{Data: map[string]interface{}{"merged": true}}
}

// newFakes returns fakes that approve everything and record into one steps.
func newFakes() (*steps, *fakeAuthorizer, *fakeConsent, *fakeFederator) {
	s := &steps{}
	return s,
		&fakeAuthorizer{steps: s},
		&fakeConsent{steps: s, outcome: consent.Outcome{Status: consent.StatusApproved}},
		&fakeFederator{steps: s}
}

const twoFetchQuery = `query { personInfo(nic: "123") { fullName vehicleCount } }`

var consentRequired = policy.Decision{ConsentRequiredFields: []policy.ConsentRequiredField{
	{FieldName: "person.fullName", SchemaID: "identity-registry-schema"},
}}

func TestExecutor_Run(t *testing.T) {
	t.Run("runs the steps in order and returns the merged response", func(t *testing.T) {
		s, a, c, f := newFakes()
		a.decision = consentRequired
		prepared := prepare(t, twoFetchQuery)

		resp, err := NewExecutor(a, c, f).Run(context.Background(), "app-123", Build(prepared))

		require.NoError(t, err)
		assert.Equal(t, graphql.Response{Data: map[string]interface{}{"merged": true}}, resp)
		assert.Equal(t, []string{"authorize", "consent", "fetch", "fetch", "merge"}, s.recorded())
		assert.Equal(t, "app-123", a.appID)
		assert.Len(t, a.fields, 2)
		assert.Same(t, prepared.Operation(), c.query)
		assert.Equal(t, []consent.ConsentField{
			{FieldName: "person.fullName", SchemaID: "identity-registry-schema", Owner: consent.OwnerCitizen},
		}, c.fields, "a field without an owner belongs to the citizen")
		assert.Len(t, f.merged, 2, "Merge gets the result of every fetch")
	})

	t.Run("doesn't ask for consent when the decision requires none", func(t *testing.T) {
		s, a, c, f := newFakes()

		_, err := NewExecutor(a, c, f).Run(context.Background(), "app-123", Build(prepare(t, twoFetchQuery)))

		require.NoError(t, err)
		assert.Equal(t, []string{"authorize", "fetch", "fetch", "merge"}, s.recorded())
	})

	t.Run("stops at a policy error", func(t *testing.T) {
		s, a, c, f := newFakes()
		denied := &policy.DeniedError{}
		a.err = denied

		_, err := NewExecutor(a, c, f).Run(context.Background(), "app-123", Build(prepare(t, twoFetchQuery)))

		var stepErr *StepError
		require.ErrorAs(t, err, &stepErr)
		assert.IsType(t, &Authorize{}, stepErr.Node)
		assert.ErrorIs(t, err, denied)
		assert.Equal(t, []string{"authorize"}, s.recorded(), "nothing runs after a rejected policy decision")
	})

	t.Run("stops at a consent error", func(t *testing.T) {
		s, a, c, f := newFakes()
		a.decision = consentRequired
		c.err = consent.ErrNoResponse

		_, err := NewExecutor(a, c, f).Run(context.Background(), "app-123", Build(prepare(t, twoFetchQuery)))

		var stepErr *StepError
		require.ErrorAs(t, err, &stepErr)
		assert.IsType(t, &Consent{}, stepErr.Node)
		assert.ErrorIs(t, err, consent.ErrNoResponse)
		assert.Equal(t, []string{"authorize", "consent"}, s.recorded(), "no provider is asked without consent")
	})

	t.Run("stops when the data owner hasn't consented", func(t *testing.T) {
		s, a, c, f := newFakes()
		a.decision = consentRequired
		portal := "https://consent.example/consents/consent-1"
		c.outcome = consent.Outcome{Status: consent.StatusPending, PortalURL: &portal}

		_, err := NewExecutor(a, c, f).Run(context.Background(), "app-123", Build(prepare(t, twoFetchQuery)))

		var notApproved *NotApprovedError
		require.ErrorAs(t, err, &notApproved)
		assert.Equal(t, c.outcome, notApproved.Outcome)
		var stepErr *StepError
		require.ErrorAs(t, err, &stepErr)
		assert.IsType(t, &Consent{}, stepErr.Node)
		assert.Equal(t, []string{"authorize", "consent"}, s.recorded())
	})

	t.Run("runs the fetches of one wave in parallel", func(t *testing.T) {
		_, a, c, f := newFakes()
		f.fetched = make(chan *federator.Fetch)
		f.release = make(chan struct{})
		// The fetches block until released, so the run ends only if both were sent
		// before either finished.
		go func() {
			<-f.fetched
			<-f.fetched
			close(f.release)
		}()

		// If the fetches ran one after the other, the first would wait until ctx ends.
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		resp, err := NewExecutor(a, c, f).Run(ctx, "app-123", Build(prepare(t, twoFetchQuery)))

		require.NoError(t, err)
		require.NoError(t, ctx.Err(), "the fetches were released together, not ended by the time limit")
		assert.Equal(t, map[string]interface{}{"merged": true}, resp.Data)
	})

	t.Run("cancels the rest of a wave when one of its steps fails", func(t *testing.T) {
		s, a, c, f := newFakes()
		a.err = stderrors.New("pdp unavailable")
		f.fetched = make(chan *federator.Fetch, 1)
		f.release = make(chan struct{}) // never closed: only cancellation ends the fetch
		prepared := prepare(t, twoFetchQuery)
		// Build never puts Authorize in a wave with a fetch; this plan does, to
		// show that the failure cancels the fetch.
		p := &Plan{federated: prepared, nodes: []Node{
			&Authorize{node: node{id: 0}},
			&Fetch{node: node{id: 1}, Fetch: prepared.Fetches()[0]},
		}}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		_, err := NewExecutor(a, c, f).Run(ctx, "app-123", p)

		var stepErr *StepError
		require.ErrorAs(t, err, &stepErr)
		assert.IsType(t, &Authorize{}, stepErr.Node)
		require.NoError(t, ctx.Err(), "the fetch ended because the wave was cancelled, not because the test timed out")
		assert.ElementsMatch(t, []string{"authorize", "fetch"}, s.recorded())
	})

	t.Run("fails a plan whose nodes can't all run", func(t *testing.T) {
		s, a, c, f := newFakes()
		p := &Plan{federated: prepare(t, twoFetchQuery), nodes: []Node{
			&Authorize{node: node{id: 0}},
			&Merge{node: node{id: 1, dependsOn: []NodeID{2}}},
		}}

		_, err := NewExecutor(a, c, f).Run(context.Background(), "app-123", p)

		require.ErrorIs(t, err, errStuck)
		assert.Equal(t, []string{"authorize"}, s.recorded())
	})
}
