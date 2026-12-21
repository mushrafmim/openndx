// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Lanka Software Foundation

package schema

import (
	"testing"

	"github.com/openndx/openndx/internal/oe/pkg/graphql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const argMappingSchema = `
type Query {
	personInfo(nic: String!): PersonInfo
	ownerOf(nic: String!): PersonInfo
}

interface Node {
	id(x: Int): ID
}

type PersonInfo implements Node {
	id(x: Int): ID
	ownedVehicles(year: Int): [Vehicle]
}

type Vehicle {
	make: String
}
`

func TestCompile_ArgMappings(t *testing.T) {
	t.Run("resolves the mappings in order", func(t *testing.T) {
		compiled, err := Compile(argMappingSchema, []*graphql.ArgMapping{
			{SchemaID: "identity-registry-v1", Source: "Query.personInfo(nic:)", Target: "person(nic:)"},
			{SchemaID: "vehicle-registry-v1", Source: "PersonInfo.ownedVehicles(year:)", Target: "vehicle.getVehicleInfos(year:)", TargetType: "Int!"},
		})
		require.NoError(t, err)

		mappings := compiled.ArgMappings()
		require.Len(t, mappings, 2)
		assert.Equal(t, graphql.ParsedArgMapping{
			SchemaID: "identity-registry-v1", SourceType: "Query", SourceField: "personInfo", SourceArgument: "nic",
			TargetPath: "person", TargetArgument: "nic",
		}, *mappings[0])
		assert.Equal(t, "PersonInfo", mappings[1].SourceType)
		assert.Equal(t, "Int!", mappings[1].TargetType.String())
	})

	t.Run("accepts the same target from different sources", func(t *testing.T) {
		_, err := Compile(argMappingSchema, []*graphql.ArgMapping{
			{SchemaID: "identity-registry-v1", Source: "Query.personInfo(nic:)", Target: "person(nic:)"},
			{SchemaID: "identity-registry-v1", Source: "Query.ownerOf(nic:)", Target: "person(nic:)"},
		})
		assert.NoError(t, err)
	})

	t.Run("accepts no mappings", func(t *testing.T) {
		compiled, err := Compile(argMappingSchema, nil)
		require.NoError(t, err)
		assert.Empty(t, compiled.ArgMappings())
	})

	valid := graphql.ArgMapping{SchemaID: "identity-registry-v1", Source: "Query.personInfo(nic:)", Target: "person(nic:)"}
	for name, tc := range map[string]struct {
		mappings []*graphql.ArgMapping
		wantErr  string
	}{
		"a nil mapping": {
			mappings: []*graphql.ArgMapping{&valid, nil},
			wantErr:  "argMappings[1] is empty",
		},
		// ArgMapping.Parse's own tests cover the other malformed values.
		"a malformed source": {
			mappings: []*graphql.ArgMapping{&valid, {SchemaID: "identity-registry-v1", Source: "personInfo-nic", Target: "person(nic:)"}},
			wantErr:  `argMappings[1].source: "personInfo-nic" is not a field argument coordinate such as Query.personInfo(nic:)`,
		},
		"an unknown type": {
			mappings: []*graphql.ArgMapping{{SchemaID: "identity-registry-v1", Source: "Person.ownedVehicles(year:)", Target: "person(year:)"}},
			wantErr:  "argMappings[0].source: Person.ownedVehicles(year:): the consumer schema has no type Person",
		},
		"an unknown field": {
			mappings: []*graphql.ArgMapping{{SchemaID: "identity-registry-v1", Source: "Query.persnInfo(nic:)", Target: "person(nic:)"}},
			wantErr:  "argMappings[0].source: Query.persnInfo(nic:): type Query has no field persnInfo",
		},
		"an unknown argument": {
			mappings: []*graphql.ArgMapping{{SchemaID: "identity-registry-v1", Source: "Query.personInfo(id:)", Target: "person(id:)"}},
			wantErr:  "argMappings[0].source: Query.personInfo(id:): field Query.personInfo has no argument id",
		},
		"an interface type": {
			mappings: []*graphql.ArgMapping{{SchemaID: "identity-registry-v1", Source: "Node.id(x:)", Target: "person(x:)"}},
			wantErr:  "argMappings[0].source: Node.id(x:): Node is not an object type",
		},
		"a repeated mapping": {
			mappings: []*graphql.ArgMapping{&valid, {SchemaID: "identity-registry-v1", Source: "Query.personInfo(nic:)", Target: "person(nic:)", TargetType: "ID!"}},
			wantErr:  "argMappings[1] repeats argMappings[0]: both map Query.personInfo(nic:) to person(nic:) in identity-registry-v1",
		},
	} {
		t.Run("rejects "+name, func(t *testing.T) {
			_, err := Compile(argMappingSchema, tc.mappings)
			assert.EqualError(t, err, tc.wantErr)
		})
	}
}
