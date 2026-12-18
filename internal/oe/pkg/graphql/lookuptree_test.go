// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Lanka Software Foundation

package graphql

import (
	"testing"

	"github.com/stretchr/testify/assert"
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
