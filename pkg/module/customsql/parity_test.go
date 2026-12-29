//go:build cgo

package customsql

import (
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
	"github.com/stretchr/testify/require"
	wasm "github.com/wasilibs/go-pgquery"
	"google.golang.org/protobuf/proto"
)

// 在同一进程对照两个实现。策略检查和参数绑定另由两种构建共享的测试覆盖。
func TestParserParity(t *testing.T) {
	for _, src := range []string{
		"select a.id from d_sales a where a.id in ($1,$2)",
		"select '中文' from d_sales where id in ($1,$2)",
		"with a as (select * from d_sales) select count(*) from a",
		"select * from d_sales /* if x */ where id=:id /* end */",
		"select * from other.d_sales; delete from d_sales",
		"select '",
	} {
		t.Run(src, func(t *testing.T) {
			nativeTokens, e := pg.Scan(src)
			wasmTokens, w := wasm.Scan(src)
			require.Equal(t, e == nil, w == nil)
			require.True(t, proto.Equal(nativeTokens, wasmTokens))
			nativeTree, e := pg.Parse(src)
			wasmTree, w := wasm.Parse(src)
			require.Equal(t, e == nil, w == nil)
			if e != nil {
				return
			}
			require.True(t, proto.Equal(nativeTree, wasmTree))
			text, e := pg.Deparse(nativeTree)
			require.NoError(t, e)
			actual, w := wasm.Deparse(wasmTree)
			require.NoError(t, w)
			require.Equal(t, text, actual)
		})
	}
}
