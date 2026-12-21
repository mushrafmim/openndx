// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Lanka Software Foundation

package schema

import (
	"fmt"

	"github.com/openndx/openndx/internal/oe/pkg/graphql"
	"github.com/vektah/gqlparser/v2/ast"
)

// resolveArgMappings parses mappings and checks each source against s: the type
// must be an object type with the field, and the field must have the argument.
// Two mappings with the same schemaId, source and target are rejected. Errors
// name the mapping by its index, as argMappings[i].
func resolveArgMappings(s *ast.Schema, mappings []*graphql.ArgMapping) ([]*graphql.ParsedArgMapping, error) {
	resolved := make([]*graphql.ParsedArgMapping, 0, len(mappings))
	seen := map[graphql.ParsedArgMapping]int{}
	for i, mapping := range mappings {
		if mapping == nil {
			return nil, fmt.Errorf("argMappings[%d] is empty", i)
		}
		m, err := mapping.Parse()
		if err != nil {
			return nil, fmt.Errorf("argMappings[%d].%w", i, err)
		}
		if err := checkSource(s, m); err != nil {
			return nil, fmt.Errorf("argMappings[%d].source: %s: %w", i, mapping.Source, err)
		}
		// TargetType is left out of the key: the same argument mapped twice is a
		// duplicate whatever types the two mappings declare.
		key := *m
		key.TargetType = nil
		if first, ok := seen[key]; ok {
			return nil, fmt.Errorf("argMappings[%d] repeats argMappings[%d]: both map %s to %s in %s",
				i, first, mapping.Source, mapping.Target, mapping.SchemaID)
		}
		seen[key] = i
		resolved = append(resolved, m)
	}
	return resolved, nil
}

// checkSource checks that the consumer argument m names exists in s.
func checkSource(s *ast.Schema, m *graphql.ParsedArgMapping) error {
	def := s.Types[m.SourceType]
	switch {
	case def == nil:
		return fmt.Errorf("the consumer schema has no type %s", m.SourceType)
	case def.Kind != ast.Object:
		// Fields of interface or union type can't be planned, so an argument
		// on an interface field would never bind.
		return fmt.Errorf("%s is not an object type", m.SourceType)
	}
	field := def.Fields.ForName(m.SourceField)
	if field == nil {
		return fmt.Errorf("type %s has no field %s", m.SourceType, m.SourceField)
	}
	if field.Arguments.ForName(m.SourceArgument) == nil {
		return fmt.Errorf("field %s.%s has no argument %s", m.SourceType, m.SourceField, m.SourceArgument)
	}
	return nil
}
