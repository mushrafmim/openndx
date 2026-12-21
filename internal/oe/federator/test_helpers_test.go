// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Lanka Software Foundation

package federator

import (
	"testing"

	"github.com/openndx/openndx/internal/oe/federator/schema"
	"github.com/openndx/openndx/internal/oe/pkg/graphql"
	"github.com/stretchr/testify/require"
)

// compileSchema compiles sdl with mappings, failing the test on an error.
func compileSchema(t *testing.T, sdl string, mappings []*graphql.ArgMapping) *schema.CompiledSchema {
	t.Helper()
	compiled, err := schema.Compile(sdl, mappings)
	require.NoError(t, err)
	return compiled
}
