// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Lanka Software Foundation

package operation

import (
	"fmt"
	"strings"

	"github.com/openndx/openndx/internal/oe/federator/schema"
	"github.com/openndx/openndx/internal/oe/pkg/graphql"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/parser"
)

// ArgumentMapping is an argument mapping resolved against the consumer schema.
type ArgumentMapping struct {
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

// ResolveArgumentMappings parses mappings and checks each source against
// compiled: the type must be an object type with the field, and the field must
// have the argument. Two mappings with the same schemaId, source and target are
// rejected. Errors name the mapping by its index, as argMappings[i].
func ResolveArgumentMappings(compiled *schema.CompiledSchema, mappings []*graphql.ArgMapping) ([]*ArgumentMapping, error) {
	resolved := make([]*ArgumentMapping, 0, len(mappings))
	seen := map[ArgumentMapping]int{}
	for i, mapping := range mappings {
		if mapping == nil {
			return nil, fmt.Errorf("argMappings[%d] is empty", i)
		}
		m, err := resolveArgumentMapping(compiled.Schema, mapping)
		if err != nil {
			return nil, fmt.Errorf("argMappings[%d].%w", i, err)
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

// resolveArgumentMapping resolves one mapping. Its errors start with the key
// they are about, so that the caller can prefix the mapping's index.
func resolveArgumentMapping(s *ast.Schema, mapping *graphql.ArgMapping) (*ArgumentMapping, error) {
	typeName, fieldName, argName, err := graphql.ParseArgumentCoordinate(mapping.Source)
	if err != nil {
		return nil, fmt.Errorf("source: %w", err)
	}
	def := s.Types[typeName]
	switch {
	case def == nil:
		return nil, fmt.Errorf("source: %s: the consumer schema has no type %s", mapping.Source, typeName)
	case def.Kind != ast.Object:
		// Fields of interface or union type can't be planned, so an argument
		// on an interface field would never bind.
		return nil, fmt.Errorf("source: %s: %s is not an object type", mapping.Source, typeName)
	}
	field := def.Fields.ForName(fieldName)
	if field == nil {
		return nil, fmt.Errorf("source: %s: type %s has no field %s", mapping.Source, typeName, fieldName)
	}
	if field.Arguments.ForName(argName) == nil {
		return nil, fmt.Errorf("source: %s: field %s.%s has no argument %s", mapping.Source, typeName, fieldName, argName)
	}

	targetPath, targetArg, err := graphql.ParseArgumentPath(mapping.Target)
	if err != nil {
		return nil, fmt.Errorf("target: %w", err)
	}

	var targetType *ast.Type
	if mapping.TargetType != "" {
		if targetType, err = parseType(mapping.TargetType); err != nil {
			return nil, fmt.Errorf("targetType: %w", err)
		}
	}
	return &ArgumentMapping{
		SchemaID:       mapping.SchemaID,
		SourceType:     typeName,
		SourceField:    fieldName,
		SourceArgument: argName,
		TargetPath:     targetPath,
		TargetArgument: targetArg,
		TargetType:     targetType,
	}, nil
}

// parseType parses a GraphQL type reference such as "[String!]!".
func parseType(s string) (*ast.Type, error) {
	doc, err := parser.ParseQuery(&ast.Source{Input: "query($v: " + s + ") { __typename }"})
	if err == nil && len(doc.Operations) == 1 && len(doc.Operations[0].VariableDefinitions) == 1 {
		// The round trip rejects anything after the type, such as a default value.
		if typ := doc.Operations[0].VariableDefinitions[0].Type; typ.String() == strings.Join(strings.Fields(s), "") {
			return typ, nil
		}
	}
	return nil, fmt.Errorf("%q is not a GraphQL type", s)
}
