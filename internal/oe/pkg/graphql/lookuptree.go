// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Lanka Software Foundation

package graphql

import (
	"errors"
	"fmt"

	"github.com/vektah/gqlparser/v2/ast"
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

// ParsedArgMapping is an ArgMapping with its source, target and targetType
// parsed.
type ParsedArgMapping struct {
	SchemaID string
	// SourceType, SourceField and SourceArgument name the consumer argument.
	SourceType     string
	SourceField    string
	SourceArgument string
	// TargetPath is the provider field the argument is attached to, and
	// TargetArgument the argument's name there.
	TargetPath     string
	TargetArgument string
	// TargetType is the provider argument's type, or nil to declare the
	// consumer argument's type.
	TargetType *ast.Type
}

// Validate checks what can be checked without a schema; see Parse.
func (m *ArgMapping) Validate() error {
	_, err := m.Parse()
	return err
}

// Parse checks that schemaId, source and target are set, and parses source,
// target and targetType. Whether source exists in the consumer schema is
// checked when the mapping is resolved against it. Each error starts with the
// key it is about, so that the caller can prefix the mapping's position, as in
// argMappings[0].source.
func (m *ArgMapping) Parse() (*ParsedArgMapping, error) {
	if m.SchemaID == "" {
		return nil, errors.New("schemaId is required")
	}
	if m.Source == "" {
		return nil, errors.New("source is required")
	}
	if m.Target == "" {
		return nil, errors.New("target is required")
	}
	typeName, fieldName, argName, err := ParseArgumentCoordinate(m.Source)
	if err != nil {
		return nil, fmt.Errorf("source: %w", err)
	}
	targetPath, targetArg, err := ParseArgumentPath(m.Target)
	if err != nil {
		return nil, fmt.Errorf("target: %w", err)
	}
	var targetType *ast.Type
	if m.TargetType != "" {
		if targetType, err = ParseType(m.TargetType); err != nil {
			return nil, fmt.Errorf("targetType: %w", err)
		}
	}
	return &ParsedArgMapping{
		SchemaID:       m.SchemaID,
		SourceType:     typeName,
		SourceField:    fieldName,
		SourceArgument: argName,
		TargetPath:     targetPath,
		TargetArgument: targetArg,
		TargetType:     targetType,
	}, nil
}
