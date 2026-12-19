package storage_test

import (
	"encoding/json"
	"errors"
	"io/fs"
	"strings"
	"testing"

	"github.com/davycun/eta/pkg/common/storage"
	"github.com/davycun/eta/pkg/module/setting"
	"github.com/stretchr/testify/require"
)

func TestStorageLegacyConfig(t *testing.T) {
	var cfg setting.StorageConfig
	require.NoError(t, json.Unmarshal([]byte(`{"platform":"local","root_folder":"dir","forward_path":"/eta","public_folder":"public","allow_filetype":".png"}`), &cfg))
	code, _, err := cfg.ResolveStorage("")
	require.NoError(t, err)
	require.Equal(t, "default", code)
	_, _, err = cfg.ResolveStorage("missing")
	require.ErrorIs(t, err, storage.ErrInvalidConfig)
	require.Equal(t, "dir", cfg.RootFolder)
	require.Equal(t, "/eta", cfg.ForwardPath)
	require.Equal(t, "public", cfg.PublicFolder)
	require.Equal(t, ".png", cfg.AllowFiletype)
}

func TestStorageInstances(t *testing.T) {
	makeConfig := func() setting.StorageConfig {
		var cfg setting.StorageConfig
		raw, err := json.Marshal(map[string]any{
			"default_code": "one",
			"instances": map[string]any{
				"one": map[string]any{"driver": "local", "config": map[string]string{"root_folder": t.TempDir()}},
				"two": map[string]any{"driver": "local", "config": map[string]string{"root_folder": t.TempDir()}},
			},
		})
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(raw, &cfg))
		return cfg
	}
	cfg := makeConfig()
	code, d, err := cfg.ResolveStorage("")
	require.NoError(t, err)
	require.Equal(t, "one", code)
	require.NoError(t, d.Put(t.Context(), "dir/file", strings.NewReader("a"), 1))
	cfg.DefaultCode = "two"
	next, other, err := cfg.ResolveStorage("")
	require.NoError(t, err)
	require.Equal(t, "two", next)
	_, err = other.Stat(t.Context(), "dir/file")
	require.ErrorIs(t, err, fs.ErrNotExist)
	_, old, err := cfg.ResolveStorage(code)
	require.NoError(t, err)
	_, err = old.Stat(t.Context(), "dir/file")
	require.NoError(t, err)
	_, isolated, err := makeConfig().ResolveStorage(code)
	require.NoError(t, err)
	_, err = isolated.Stat(t.Context(), "dir/file")
	require.ErrorIs(t, err, fs.ErrNotExist)
	_, _, err = cfg.ResolveStorage("missing")
	require.ErrorIs(t, err, storage.ErrInvalidConfig)
}

func TestStorageRegistration(t *testing.T) {
	name := t.TempDir()
	factory := func(raw json.RawMessage) (storage.Driver, error) {
		if string(raw) != "{}" {
			return nil, errors.New("sensitive value")
		}
		return storage.Instance{Driver: "local", Config: json.RawMessage(`{"root_folder":"."}`)}.NewDriver()
	}
	require.NoError(t, storage.Register(name, factory))
	require.ErrorIs(t, storage.Register(name, factory), storage.ErrInvalidConfig)
	inst := storage.Instance{Driver: name, Config: json.RawMessage("{}")}
	_, err := inst.NewDriver()
	require.NoError(t, err)
	inst.Config = nil
	_, err = inst.NewDriver()
	require.ErrorIs(t, err, storage.ErrInvalidConfig)
	require.NotContains(t, err.Error(), "sensitive value")
	_, err = (storage.Instance{Driver: "unknown"}).NewDriver()
	require.ErrorIs(t, err, storage.ErrInvalidConfig)
}

func TestStorageConcurrentRegistration(t *testing.T) {
	name := t.TempDir()
	factory := func(raw json.RawMessage) (storage.Driver, error) {
		return storage.Instance{Driver: "local", Config: raw}.NewDriver()
	}
	results := make(chan error, 8)
	for range cap(results) {
		go func() { results <- storage.Register(name, factory) }()
	}
	successes := 0
	for range cap(results) {
		if err := <-results; err == nil {
			successes++
		} else {
			require.ErrorIs(t, err, storage.ErrInvalidConfig)
		}
	}
	require.Equal(t, 1, successes)
}
