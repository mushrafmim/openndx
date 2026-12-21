// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Lanka Software Foundation

// Package schema supplies the consumer schema the federator plans queries
// against, with the argument mappings resolved against it.
package schema

import (
	"fmt"
	"os"

	"github.com/openndx/openndx/internal/oe/pkg/graphql"
)

// Load reads the consumer schema file at path and compiles it with mappings.
// The OE loads it once at startup: to change the schema or the argument
// mappings, deploy a new configuration and restart.
func Load(path string, mappings []*graphql.ArgMapping) (*CompiledSchema, error) {
	sdl, err := os.ReadFile(path) //nolint:gosec // schemaPath from the operator's config file
	if err != nil {
		return nil, fmt.Errorf("read schema file: %w", err)
	}
	compiled, err := Compile(string(sdl), mappings)
	if err != nil {
		return nil, fmt.Errorf("compile schema file %s: %w", path, err)
	}
	return compiled, nil
}
