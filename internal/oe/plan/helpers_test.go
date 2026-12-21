// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Lanka Software Foundation

package plan

import (
	"context"
	"testing"

	"github.com/openndx/openndx/internal/oe/federator"
	"github.com/openndx/openndx/internal/oe/federator/schema"
	"github.com/openndx/openndx/internal/oe/pkg/graphql"
	"github.com/stretchr/testify/require"
)

// personSchemaSDL serves a person from two providers, so a query for both of its
// fields plans two fetches.
const personSchemaSDL = `
	directive @sourceInfo(providerField: String!, schemaId: String!) on FIELD_DEFINITION
	type Query {
		personInfo(nic: String!): PersonInfo
	}
	type PersonInfo {
		fullName: String @sourceInfo(providerField: "person.fullName", schemaId: "identity-registry-schema")
		vehicleCount: Int @sourceInfo(providerField: "owner.vehicleCount", schemaId: "vehicle-registry-schema")
	}
`

var personArgMappings = []*graphql.ArgMapping{
	{SchemaID: "identity-registry-schema", Source: "Query.personInfo(nic:)", Target: "person(nic:)"},
	{SchemaID: "vehicle-registry-schema", Source: "Query.personInfo(nic:)", Target: "owner(nic:)"},
}

// noProviders is a provider registry without providers. Preparing a query
// doesn't ask one.
type noProviders struct{}

func (noProviders) Get(string) (federator.ProviderClient, bool) { return nil, false }

// prepare returns the federator's plan for query against personSchemaSDL.
func prepare(t *testing.T, query string) *federator.Plan {
	t.Helper()
	compiled, err := schema.Compile(personSchemaSDL, personArgMappings)
	require.NoError(t, err)
	f, err := federator.New(noProviders{}, compiled, nil)
	require.NoError(t, err)
	prepared, rejected := f.Prepare(context.Background(), graphql.Request{Query: query})
	require.Nil(t, rejected)
	return prepared
}

// requireRules fails the test unless p follows the rules every plan must:
//
//   - each node's ID is its index, and it depends only on nodes before it, so
//     the plan has no cycle and can always run;
//   - the first node is the only Authorize node, and every other node depends on
//     it, so a query the policy rejects sends nothing else;
//   - every Fetch depends on a Consent node, so no provider is asked before the
//     data owner has consented;
//   - the last node is the only Merge node.
func requireRules(t *testing.T, p *Plan) {
	t.Helper()
	nodes := p.Nodes()
	require.NotEmpty(t, nodes)

	// reaches[i] is the set of nodes that node i depends on, directly or not.
	reaches := make([]map[NodeID]bool, len(nodes))
	for i, n := range nodes {
		require.Equal(t, NodeID(i), n.ID(), "node %d has ID %d", i, n.ID())
		reaches[i] = map[NodeID]bool{}
		for _, dep := range n.DependsOn() {
			require.Less(t, int(dep), i, "node %d depends on node %d, which isn't before it", i, dep)
			reaches[i][dep] = true
			for id := range reaches[dep] {
				reaches[i][id] = true
			}
		}
	}

	_, ok := nodes[0].(*Authorize)
	require.True(t, ok, "the first node is %T, not *Authorize", nodes[0])
	_, ok = nodes[len(nodes)-1].(*Merge)
	require.True(t, ok, "the last node is %T, not *Merge", nodes[len(nodes)-1])

	for i, n := range nodes[1:] {
		id := NodeID(i + 1)
		require.True(t, reaches[id][0], "node %d (%T) doesn't depend on Authorize", id, n)
		switch n.(type) {
		case *Authorize:
			t.Fatalf("node %d is a second Authorize node", id)
		case *Merge:
			require.Equal(t, len(nodes)-1, int(id), "node %d is a Merge node before the last", id)
		case *Fetch:
			consented := false
			for dep := range reaches[id] {
				if _, ok := nodes[dep].(*Consent); ok {
					consented = true
				}
			}
			require.True(t, consented, "Fetch node %d doesn't depend on a Consent node", id)
		}
	}
}
