//go:build test
// +build test

package util

import (
	"os"
	"testing"

	"github.com/Hsn723/ct-monitor/internal/testutil"
	"github.com/stretchr/testify/assert"
)

func TestLoadCACert(t *testing.T) {
	caCert, key, err := testutil.CreateTestCA()
	defer os.Remove(caCert.Name())
	defer os.Remove(key.Name())
	assert.NoError(t, err)
	pool, err := LoadCACert(caCert.Name())
	assert.NoError(t, err)
	assert.NotNil(t, pool)
	nilPool, err := LoadCACert("hoge")
	assert.Error(t, err)
	assert.Nil(t, nilPool)
}
