// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Lanka Software Foundation

package operation

import (
	"strconv"
	"strings"
	"testing"

	"github.com/openndx/openndx/internal/oe/pkg/graphql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolveArgumentMappings(t *testing.T) {
	t.Run("resolves source, target and targetType", func(t *testing.T) {
		resolved, err := ResolveArgumentMappings(compile(t), []*graphql.ArgMapping{
			{SchemaID: "identity-registry-v1", Source: "Query.personInfo(nic:)", Target: "person(nic:)"},
			{SchemaID: "vehicle-registry-v1", Source: "PersonInfo.ownedVehicles(year:)", Target: "vehicle.getVehicleInfos(year:)", TargetType: "Int!"},
		})
		require.NoError(t, err)
		require.Len(t, resolved, 2)

		assert.Equal(t, ArgumentMapping{
			SchemaID: "identity-registry-v1", SourceType: "Query", SourceField: "personInfo", SourceArgument: "nic",
			TargetPath: "person", TargetArgument: "nic",
		}, *resolved[0])
		assert.Equal(t, "PersonInfo", resolved[1].SourceType)
		assert.Equal(t, "ownedVehicles", resolved[1].SourceField)
		assert.Equal(t, "year", resolved[1].SourceArgument)
		assert.Equal(t, "vehicle.getVehicleInfos", resolved[1].TargetPath)
		assert.Equal(t, "year", resolved[1].TargetArgument)
		assert.Equal(t, "Int!", resolved[1].TargetType.String())
	})

	t.Run("accepts the same target from different sources", func(t *testing.T) {
		_, err := ResolveArgumentMappings(compile(t), []*graphql.ArgMapping{
			{SchemaID: "identity-registry-v1", Source: "Query.personInfo(nic:)", Target: "person(nic:)"},
			{SchemaID: "identity-registry-v1", Source: "Query.ownerOf(nic:)", Target: "person(nic:)"},
		})
		assert.NoError(t, err)
	})

	t.Run("accepts no mappings", func(t *testing.T) {
		resolved, err := ResolveArgumentMappings(compile(t), nil)
		require.NoError(t, err)
		assert.Empty(t, resolved)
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
		"a malformed source": {
			mappings: []*graphql.ArgMapping{{SchemaID: "identity-registry-v1", Source: "personInfo-nic", Target: "person(nic:)"}},
			wantErr:  `argMappings[0].source: "personInfo-nic" is not a field argument coordinate such as Query.personInfo(nic:)`,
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
		"a malformed target": {
			mappings: []*graphql.ArgMapping{{SchemaID: "identity-registry-v1", Source: "Query.personInfo(nic:)", Target: "person"}},
			wantErr:  `argMappings[0].target: "person" is not a field path and argument such as person.address(lang:)`,
		},
		"a targetType that isn't a GraphQL type": {
			mappings: []*graphql.ArgMapping{{SchemaID: "identity-registry-v1", Source: "Query.personInfo(nic:)", Target: "person(nic:)", TargetType: "[ID"}},
			wantErr:  `argMappings[0].targetType: "[ID" is not a GraphQL type`,
		},
		"a repeated mapping": {
			mappings: []*graphql.ArgMapping{&valid, {SchemaID: "identity-registry-v1", Source: "Query.personInfo(nic:)", Target: "person(nic:)", TargetType: "ID!"}},
			wantErr:  "argMappings[1] repeats argMappings[0]: both map Query.personInfo(nic:) to person(nic:) in identity-registry-v1",
		},
	} {
		t.Run("rejects "+name, func(t *testing.T) {
			_, err := ResolveArgumentMappings(compile(t), tc.mappings)
			assert.EqualError(t, err, tc.wantErr)
		})
	}
}

func TestParseType(t *testing.T) {
	for _, s := range []string{"ID", "ID!", "[String!]!", " [ String ! ] "} {
		typ, err := parseType(s)
		require.NoError(t, err, s)
		assert.Equal(t, strings.Join(strings.Fields(s), ""), typ.String())
	}
	for _, s := range []string{"", "!", "[String", "String = 1", "String) { a } query q($b: Int", "String @deprecated"} {
		_, err := parseType(s)
		assert.EqualError(t, err, strconv.Quote(s)+" is not a GraphQL type")
	}
}
