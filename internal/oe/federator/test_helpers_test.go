// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Lanka Software Foundation

package federator

import (
	"context"

	"github.com/openndx/openndx/internal/oe/federator/schema"
	"github.com/openndx/openndx/internal/oe/pkg/graphql"
)

// staticSchema is a SchemaSource that always serves sdl, compiled with mappings.
type staticSchema struct {
	sdl      string
	mappings []*graphql.ArgMapping
}

func (s staticSchema) Active(context.Context) (*schema.CompiledSchema, error) {
	return schema.Compile(s.sdl, s.mappings)
}
