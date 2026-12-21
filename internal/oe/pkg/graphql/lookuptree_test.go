// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Lanka Software Foundation

package graphql

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestArgMapping_Validate(t *testing.T) {
	valid := ArgMapping{SchemaID: "identity-registry-v1", Source: "Query.personInfo(nic:)", Target: "person(nic:)", TargetType: "ID!"}

	t.Run("accepts a complete mapping", func(t *testing.T) {
		assert.NoError(t, valid.Validate())
	})

	t.Run("accepts a mapping without targetType", func(t *testing.T) {
		m := valid
		m.TargetType = ""
		assert.NoError(t, m.Validate())
	})

	t.Run("parses source, target and targetType", func(t *testing.T) {
		m := ArgMapping{SchemaID: "vehicle-registry-v1", Source: "PersonInfo.ownedVehicles(year:)", Target: "vehicle.getVehicleInfos(year:)", TargetType: "Int!"}
		parsed, err := m.Parse()
		require.NoError(t, err)
		assert.Equal(t, "Int!", parsed.TargetType.String())
		parsed.TargetType = nil
		assert.Equal(t, ParsedArgMapping{
			SchemaID: "vehicle-registry-v1", SourceType: "PersonInfo", SourceField: "ownedVehicles", SourceArgument: "year",
			TargetPath: "vehicle.getVehicleInfos", TargetArgument: "year",
		}, *parsed)
	})

	t.Run("leaves TargetType nil without targetType", func(t *testing.T) {
		m := valid
		m.TargetType = ""
		parsed, err := m.Parse()
		require.NoError(t, err)
		assert.Nil(t, parsed.TargetType)
	})

	for name, tc := range map[string]struct {
		change  func(*ArgMapping)
		wantErr string
	}{
		"no schemaId": {
			change:  func(m *ArgMapping) { m.SchemaID = "" },
			wantErr: "schemaId is required",
		},
		"no source": {
			change:  func(m *ArgMapping) { m.Source = "" },
			wantErr: "source is required",
		},
		"no target": {
			change:  func(m *ArgMapping) { m.Target = "" },
			wantErr: "target is required",
		},
		"a malformed source": {
			change:  func(m *ArgMapping) { m.Source = "personInfo-nic" },
			wantErr: `source: "personInfo-nic" is not a field argument coordinate such as Query.personInfo(nic:)`,
		},
		"a malformed target": {
			change:  func(m *ArgMapping) { m.Target = "person" },
			wantErr: `target: "person" is not a field path and argument such as person.address(lang:)`,
		},
		"a targetType that isn't a GraphQL type": {
			change:  func(m *ArgMapping) { m.TargetType = "[ID" },
			wantErr: `targetType: "[ID" is not a GraphQL type`,
		},
	} {
		t.Run("rejects "+name, func(t *testing.T) {
			m := valid
			tc.change(&m)
			assert.EqualError(t, m.Validate(), tc.wantErr)
		})
	}
}
