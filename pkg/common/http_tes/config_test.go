package http_tes

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFindFile(t *testing.T) {
	root := t.TempDir()
	name := filepath.Join(".local", "config_local.yml")
	require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(root, name)), 0700))
	require.NoError(t, os.WriteFile(filepath.Join(root, name), nil, 0600))
	child := filepath.Join(root, "pkg", "example")
	require.NoError(t, os.MkdirAll(child, 0700))
	t.Chdir(child)
	found, err := findFile(name)
	require.NoError(t, err)
	require.FileExists(t, found)
	// A nested Go module must not accidentally migrate its parent's database.
	require.NoError(t, os.WriteFile("go.mod", nil, 0600))
	_, err = findFile(name)
	require.ErrorContains(t, err, "config_local.yml")
}
