// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Lanka Software Foundation

package graphql

import (
	"errors"
	"fmt"
)

// ArgMapping maps a consumer query argument to a provider query argument.
type ArgMapping struct {
	// SchemaID is the provider schema the target argument belongs to.
	SchemaID string `json:"schemaId" yaml:"schemaId"`
	// Source is the consumer argument as a schema coordinate, such as
	// "Query.personInfo(nic:)". See ParseArgumentCoordinate.
	Source string `json:"source" yaml:"source"`
	// Target is the provider field path and argument, such as
	// "vehicle.getVehicleInfos(ownerNic:)". See ParseArgumentPath.
	Target string `json:"target" yaml:"target"`
	// TargetType is the provider argument's GraphQL type, such as "ID!". When
	// empty, the consumer argument's type is used.
	TargetType string `json:"targetType,omitempty" yaml:"targetType,omitempty"`
}

// Validate checks what can be checked without a schema: schemaId, source and
// target are set, and source, target and targetType are well formed. Whether
// source exists in the consumer schema is checked when the mapping is resolved
// against it. Each error starts with the key it is about, so that the caller
// can prefix the mapping's position, as in argMappings[0].source.
func (m *ArgMapping) Validate() error {
	for _, key := range []struct{ name, value string }{
		{"schemaId", m.SchemaID},
		{"source", m.Source},
		{"target", m.Target},
	} {
		if key.value == "" {
			return errors.New(key.name + " is required")
		}
	}
	if _, _, _, err := ParseArgumentCoordinate(m.Source); err != nil {
		return fmt.Errorf("source: %w", err)
	}
	if _, _, err := ParseArgumentPath(m.Target); err != nil {
		return fmt.Errorf("target: %w", err)
	}
	if m.TargetType != "" {
		if _, err := ParseType(m.TargetType); err != nil {
			return fmt.Errorf("targetType: %w", err)
		}
	}
	return nil
}
