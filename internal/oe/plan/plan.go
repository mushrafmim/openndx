// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Lanka Software Foundation

// Package plan plans every step of a consumer query as a graph of nodes, and
// runs the graph. The steps are the policy decision (Authorize), the data
// owner's consent (Consent), one provider fetch per Fetch node, and building the
// consumer response (Merge).
//
// Each node names the nodes it depends on, and the Executor orders the steps
// from those dependencies. So the order of a query is decided by the planner,
// and how the steps run is decided by the executor, and either can change
// without the other.
package plan

import (
	"github.com/openndx/openndx/internal/oe/consent"
	"github.com/openndx/openndx/internal/oe/federator"
	"github.com/openndx/openndx/internal/oe/policy"
)

// NodeID identifies a node within its Plan.
type NodeID int

// Node is one step of a Plan: *Authorize, *Consent, *Fetch or *Merge.
type Node interface {
	// ID returns the node's ID in its plan.
	ID() NodeID
	// DependsOn returns the nodes that must finish before this one starts.
	DependsOn() []NodeID

	// isNode keeps the set of nodes to this package's, which the Executor runs.
	isNode()
}

type node struct {
	id        NodeID
	dependsOn []NodeID
}

func (n node) ID() NodeID          { return n.id }
func (n node) DependsOn() []NodeID { return n.dependsOn }
func (node) isNode()               {}

// Authorize asks the policy whether the application may read Fields. It fails
// the query when the application may not, and its decision says whether the
// Consent node must ask the data owner.
type Authorize struct {
	node
	Fields []policy.RequiredField
}

// Consent obtains the data owner's consent to the fields that the Authorize
// node's decision requires consent to. When the decision requires none, it does
// nothing, so the owner is not identified. Owner is the query that identifies
// the data owner.
type Consent struct {
	node
	Owner consent.Query
}

// Fetch sends one provider operation of the federator's plan.
type Fetch struct {
	node
	Fetch *federator.Fetch
}

// Merge builds the consumer response from the results of the Fetch nodes.
type Merge struct {
	node
}

// Plan is the graph of steps that answers one consumer query. Build one with Build.
type Plan struct {
	federated *federator.Plan
	// nodes lists every node after the nodes it depends on.
	nodes []Node
}

// Nodes returns the nodes of p, each after the nodes it depends on.
func (p *Plan) Nodes() []Node {
	return p.nodes
}

// Build plans the steps that answer federated, which the federator prepared:
//
//	Authorize → Consent → every Fetch → Merge
//
// Authorize comes first, so a query the policy rejects sends nothing else.
// Every Fetch waits for Consent, so no provider is asked before the data owner
// has consented. The fetches depend only on Consent, so they may run in
// parallel. The plan doesn't depend on the policy's decision: Consent reads the
// decision when it runs.
func Build(federated *federator.Plan) *Plan {
	p := &Plan{federated: federated}
	add := func(n Node) NodeID {
		p.nodes = append(p.nodes, n)
		return n.ID()
	}
	next := func(dependsOn ...NodeID) node {
		return node{id: NodeID(len(p.nodes)), dependsOn: dependsOn}
	}

	authorize := add(&Authorize{node: next(), Fields: requiredFields(federated)})
	obtainConsent := add(&Consent{node: next(authorize), Owner: federated.Operation()})

	// Without fetches, Merge still runs after Consent, and rejects the query.
	merged := []NodeID{obtainConsent}
	if fetches := federated.Fetches(); len(fetches) > 0 {
		merged = nil
		for _, fetch := range fetches {
			merged = append(merged, add(&Fetch{node: next(obtainConsent), Fetch: fetch}))
		}
	}
	add(&Merge{node: next(merged...)})
	return p
}

// requiredFields returns the provider fields federated reads, as the policy names them.
func requiredFields(federated *federator.Plan) []policy.RequiredField {
	var fields []policy.RequiredField
	for _, field := range federated.RequiredFields() {
		fields = append(fields, policy.RequiredField{FieldName: field.FieldName, SchemaID: field.SchemaID})
	}
	return fields
}
