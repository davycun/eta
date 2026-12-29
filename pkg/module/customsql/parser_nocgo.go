//go:build !cgo

package customsql

import (
	"log"
	"sync"

	pg "github.com/pganalyze/pg_query_go/v6"
	wasm "github.com/wasilibs/go-pgquery"
)

// 上游为每个并发实例单独编译运行时。串行复用实例，最多接纳 8 个在途调用。
var parserSlots = make(chan struct{}, 8)
var parserMu sync.Mutex

func wasmCall[T any](call func() (T, error)) (result T, err error) {
	select {
	case parserSlots <- struct{}{}:
	default:
		return result, limited
	}
	defer func() {
		<-parserSlots
		if recover() != nil {
			log.Print("customsql: WASM 解析器初始化或调用失败")
			err = failed
		}
	}()
	parserMu.Lock()
	defer parserMu.Unlock()
	result, err = call()
	if err != nil {
		err = invalid
	}
	return
}

func scanSQL(src string) (*pg.ScanResult, error) {
	return wasmCall(func() (*pg.ScanResult, error) { return wasm.Scan(src) })
}

func parseSQL(src string) (*pg.ParseResult, error) {
	return wasmCall(func() (*pg.ParseResult, error) { return wasm.Parse(src) })
}

func deparseSQL(tree *pg.ParseResult) (string, error) {
	return wasmCall(func() (string, error) { return wasm.Deparse(tree) })
}
