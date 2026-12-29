package customsql

import (
	"os"
	"slices"
	"testing"
	"time"
)

const reportSQL = "SELECT a.label, count(*) FROM d_sales a JOIN d_sales b ON a.label=b.label WHERE a.label=:label GROUP BY a.label"

func measureCompile(t *testing.T, f func(map[string]any) (statement, error)) {
	if os.Getenv("ETA_SQL_SAMPLE") != "yes" {
		t.Skip("设置 ETA_SQL_SAMPLE=yes 采集逐请求延迟")
	}
	for round := 0; round < 5; round++ {
		var samples []time.Duration
		for i := 0; i < 1000; i++ {
			p := map[string]any{"label": i}
			start := time.Now()
			_, err := f(p)
			samples = append(samples, time.Since(start))
			if err != nil {
				t.Fatal(err)
			}
		}
		slices.Sort(samples)
		t.Logf("compile p95=%v", samples[949])
	}
}

func TestCompileLatency(t *testing.T) {
	measureCompile(t, func(p map[string]any) (statement, error) { return compile(reportSQL, "app", p, nil, false) })
}

func BenchmarkCompile(b *testing.B) {
	for _, sql := range []string{"select * from d_sales", reportSQL, "select * from d_sales /* if ids != null */ where id in (:ids) /* end */"} {
		b.Run(sql, func(b *testing.B) {
			p := map[string]any{"label": "sale", "ids": []any{1, 2, 3}}
			for b.Loop() {
				if _, err := compile(sql, "app", p, nil, false); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
