package storage_test

import (
	"testing"

	"github.com/davycun/eta/pkg/common/storage"
	"github.com/stretchr/testify/assert"
)

func TestAppStorageFolder(t *testing.T) {
	str := storage.AppStorageFolder("appId")
	assert.Equal(t, str, "/data/eta_storage/appId")
}
