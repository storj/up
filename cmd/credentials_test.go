// Copyright (C) 2026 Storj Labs, Inc.
// See LICENSE for copying information.

package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"storj.io/storj-up/pkg/common"
)

func TestConsoleAuthTokenFromCompose(t *testing.T) {
	writeCompose := func(t *testing.T, environment string) string {
		dir := t.TempDir()
		compose := "services:\n  satellite-api:\n    image: storj\n    environment:\n" + environment
		require.NoError(t, os.WriteFile(filepath.Join(dir, common.ComposeFileName), []byte(compose), 0o644))
		return dir
	}

	t.Run("no compose file", func(t *testing.T) {
		token, err := consoleAuthTokenFromCompose(t.TempDir())
		require.NoError(t, err)
		require.Empty(t, token)
	})

	t.Run("token set", func(t *testing.T) {
		dir := writeCompose(t, "      STORJ_CONSOLE_AUTH_TOKEN: my-suppa-secret-key\n      STORJ_CONSOLE_AUTH_TOKEN_SECRET: other\n")
		token, err := consoleAuthTokenFromCompose(dir)
		require.NoError(t, err)
		require.Equal(t, "my-suppa-secret-key", token)
	})

	t.Run("token not set", func(t *testing.T) {
		dir := writeCompose(t, "      STORJ_CONSOLE_AUTH_TOKEN_SECRET: other\n")
		token, err := consoleAuthTokenFromCompose(dir)
		require.NoError(t, err)
		require.Empty(t, token)
	})
}
