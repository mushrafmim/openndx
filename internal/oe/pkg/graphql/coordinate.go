// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Lanka Software Foundation

package graphql

import (
	"fmt"
	"strings"

	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/parser"
)

// ParseType parses a GraphQL type reference such as "[String!]!".
func ParseType(s string) (*ast.Type, error) {
	doc, err := parser.ParseQuery(&ast.Source{Input: "query($v: " + s + ") { __typename }"})
	if err == nil && len(doc.Operations) == 1 && len(doc.Operations[0].VariableDefinitions) == 1 {
		// The round trip rejects anything after the type, such as a default value.
		if typ := doc.Operations[0].VariableDefinitions[0].Type; typ.String() == strings.Join(strings.Fields(s), "") {
			return typ, nil
		}
	}
	return nil, fmt.Errorf("%q is not a GraphQL type", s)
}

// ParseArgumentCoordinate parses a schema coordinate that names a field
// argument, Type.field(argument:), as the GraphQL spec defines it, such as
// "Query.personInfo(nic:)". Other coordinates, such as a type, a field or a
// directive argument, are rejected.
func ParseArgumentCoordinate(s string) (typeName, fieldName, argName string, err error) {
	path, argName, ok := splitArgument(s)
	segments := strings.Split(path, ".")
	if !ok || len(segments) != 2 || !isName(segments[0]) || !isName(segments[1]) {
		return "", "", "", fmt.Errorf("%q is not a field argument coordinate such as Query.personInfo(nic:)", s)
	}
	return segments[0], segments[1], argName, nil
}

// ParseArgumentPath parses a dot-separated field path followed by an argument,
// such as "vehicle.getVehicleInfos(ownerNic:)", into the path
// ("vehicle.getVehicleInfos") and the argument name ("ownerNic").
func ParseArgumentPath(s string) (path, argName string, err error) {
	path, argName, ok := splitArgument(s)
	if ok {
		for segment := range strings.SplitSeq(path, ".") {
			if !isName(segment) {
				ok = false
				break
			}
		}
	}
	if !ok {
		return "", "", fmt.Errorf("%q is not a field path and argument such as person.address(lang:)", s)
	}
	return path, argName, nil
}

// splitArgument splits "head(argument:)" into head and argument.
func splitArgument(s string) (head, argName string, ok bool) {
	head, rest, found := strings.Cut(s, "(")
	argName, found2 := strings.CutSuffix(rest, ":)")
	if !found || !found2 || !isName(argName) {
		return "", "", false
	}
	return head, argName, true
}

// isName reports whether s is a GraphQL Name: /[_A-Za-z][_0-9A-Za-z]*/.
func isName(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		letter := r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
		if !letter && (i == 0 || r < '0' || r > '9') {
			return false
		}
	}
	return true
}
