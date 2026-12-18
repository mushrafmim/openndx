// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Lanka Software Foundation

package graphql

import (
	"fmt"
	"regexp"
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

// name is the GraphQL Name token.
const name = `[_A-Za-z][_0-9A-Za-z]*`

var (
	// argumentCoordinate matches Type.field(argument:), capturing the three names.
	argumentCoordinate = regexp.MustCompile(`^(` + name + `)\.(` + name + `)\((` + name + `):\)$`)
	// argumentPath matches a.b.c(argument:), capturing the path and the argument.
	argumentPath = regexp.MustCompile(`^(` + name + `(?:\.` + name + `)*)\((` + name + `):\)$`)
)

// ParseArgumentCoordinate parses a schema coordinate that names a field
// argument, Type.field(argument:), as the GraphQL spec defines it, such as
// "Query.personInfo(nic:)". Other coordinates, such as a type, a field or a
// directive argument, are rejected.
func ParseArgumentCoordinate(s string) (typeName, fieldName, argName string, err error) {
	m := argumentCoordinate.FindStringSubmatch(s)
	if m == nil {
		return "", "", "", fmt.Errorf("%q is not a field argument coordinate such as Query.personInfo(nic:)", s)
	}
	return m[1], m[2], m[3], nil
}

// ParseArgumentPath parses a dot-separated field path followed by an argument,
// such as "vehicle.getVehicleInfos(ownerNic:)", into the path
// ("vehicle.getVehicleInfos") and the argument name ("ownerNic").
func ParseArgumentPath(s string) (path, argName string, err error) {
	m := argumentPath.FindStringSubmatch(s)
	if m == nil {
		return "", "", fmt.Errorf("%q is not a field path and argument such as person.address(lang:)", s)
	}
	return m[1], m[2], nil
}
