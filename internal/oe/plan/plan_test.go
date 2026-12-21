// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Lanka Software Foundation

package plan

import (
	"testing"

	"github.com/openndx/openndx/internal/oe/policy"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuild(t *testing.T) {
	t.Run("authorizes, obtains consent, fetches in parallel and merges", func(t *testing.T) {
		prepared := prepare(t, `query { personInfo(nic: "123") { fullName vehicleCount } }`)
		require.Len(t, prepared.Fetches(), 2)

		p := Build(prepared)

		requireRules(t, p)
		nodes := p.Nodes()
		require.Len(t, nodes, 5)

		authorize := nodes[0].(*Authorize)
		assert.Empty(t, authorize.DependsOn())
		assert.Equal(t, []policy.RequiredField{
			{FieldName: "person.fullName", SchemaID: "identity-registry-schema"},
			{FieldName: "owner.vehicleCount", SchemaID: "vehicle-registry-schema"},
		}, authorize.Fields, "Authorize asks about every field the federator's plan reads")

		obtainConsent := nodes[1].(*Consent)
		assert.Equal(t, []NodeID{0}, obtainConsent.DependsOn())
		assert.Same(t, prepared.Operation(), obtainConsent.Owner, "the data owner is identified from the query's operation")

		for i, fetch := range prepared.Fetches() {
			node := nodes[2+i].(*Fetch)
			assert.Same(t, fetch, node.Fetch)
			assert.Equal(t, []NodeID{1}, node.DependsOn(), "fetches depend only on Consent, so they may run together")
		}

		assert.Equal(t, []NodeID{2, 3}, nodes[4].(*Merge).DependsOn(), "Merge waits for every fetch")
	})

	t.Run("merges after consent when the federator's plan has no fetches", func(t *testing.T) {
		prepared := prepare(t, `query { personInfo(nic: "123") { __typename } }`)
		require.Empty(t, prepared.Fetches())

		p := Build(prepared)

		requireRules(t, p)
		nodes := p.Nodes()
		require.Len(t, nodes, 3)
		assert.Empty(t, nodes[0].(*Authorize).Fields)
		assert.Equal(t, []NodeID{1}, nodes[2].(*Merge).DependsOn())
	})
}
