//go:build !cgo

package customsql

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParserLimit(t *testing.T) {
	for range cap(parserSlots) {
		parserSlots <- struct{}{}
	}
	_, err := compile(reportSQL, "app", nil, nil, false)
	for range cap(parserSlots) {
		<-parserSlots
	}
	require.ErrorIs(t, err, limited)
	_, err = wasmCall(func() (string, error) { panic("init") })
	require.ErrorIs(t, err, failed)
	require.Empty(t, parserSlots)
	_, err = compile("select id from d_sales", "app", nil, nil, false)
	require.NoError(t, err)
}
