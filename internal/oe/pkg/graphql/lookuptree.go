// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Lanka Software Foundation

package graphql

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
