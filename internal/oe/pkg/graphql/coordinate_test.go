// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Lanka Software Foundation

package graphql

import (
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseType(t *testing.T) {
	for _, s := range []string{"ID", "ID!", "[String!]!", " [ String ! ] "} {
		typ, err := ParseType(s)
		require.NoError(t, err, s)
		assert.Equal(t, strings.Join(strings.Fields(s), ""), typ.String())
	}
	for _, s := range []string{"", "!", "[String", "String = 1", "String) { a } query q($b: Int", "String @deprecated"} {
		_, err := ParseType(s)
		assert.EqualError(t, err, strconv.Quote(s)+" is not a GraphQL type")
	}
}

func TestParseArgumentCoordinate(t *testing.T) {
	typeName, fieldName, argName, err := ParseArgumentCoordinate("Query.personInfo(nic:)")
	require.NoError(t, err)
	assert.Equal(t, []string{"Query", "personInfo", "nic"}, []string{typeName, fieldName, argName})

	typeName, fieldName, argName, err = ParseArgumentCoordinate("_Person2.owned_Vehicles(year2:)")
	require.NoError(t, err)
	assert.Equal(t, []string{"_Person2", "owned_Vehicles", "year2"}, []string{typeName, fieldName, argName})

	for _, s := range []string{
		"",
		"Query",
		"Query.personInfo",
		"Query.personInfo()",
		"Query.personInfo(nic)",
		"Query.personInfo(nic:",
		"Query.personInfo(nic:) ",
		" Query.personInfo(nic:)",
		"Query.personInfo( nic:)",
		"Query.personInfo(nic:).x",
		"Query.personInfo(nic:)(lang:)",
		"Query.personInfo.address(lang:)",
		"personInfo(nic:)",
		".personInfo(nic:)",
		"Query.(nic:)",
		"@deprecated(reason:)",
		"Query.personInfo(1nic:)",
		"personInfo-nic",
		"Query.person-info(nic:)",
		"Query.personInfo(nic:)\n",
		"Query.pérson(nic:)",
	} {
		_, _, _, err := ParseArgumentCoordinate(s)
		assert.Error(t, err, s)
	}
}

func TestParseArgumentPath(t *testing.T) {
	for s, want := range map[string][2]string{
		"person(nic:)":                       {"person", "nic"},
		"vehicle.getVehicleInfos(ownerNic:)": {"vehicle.getVehicleInfos", "ownerNic"},
		"a.b.c.d(_x:)":                       {"a.b.c.d", "_x"},
	} {
		path, argName, err := ParseArgumentPath(s)
		require.NoError(t, err, s)
		assert.Equal(t, want, [2]string{path, argName}, s)
	}

	for _, s := range []string{
		"",
		"person",
		"person.nic",
		"(nic:)",
		"person(nic)",
		"person()",
		"person(nic:) ",
		"person..address(lang:)",
		".person(nic:)",
		"person.(nic:)",
		"person(nic:).address",
		"person(nic:)(lang:)",
		"per son(nic:)",
		"person(nic:lang:)",
		"person(nic:)\n",
		"pérson(nic:)",
	} {
		_, _, err := ParseArgumentPath(s)
		assert.Error(t, err, s)
	}
}
