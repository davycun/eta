package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/xuri/excelize/v2"
)

type exportPart struct {
	page int
	ids  []string
	hash [32]byte
	size int64
	err  error
}

func partPath(dir string, page int) string { return filepath.Join(dir, fmt.Sprintf("%d.xlsx", page)) }

// WriteExportBook 使用流式写入生成一个工作表，供通用导出和自定义 SQL 共用。
func WriteExportBook(path string, fill func(*excelize.StreamWriter) error) error {
	book := excelize.NewFile()
	defer book.Close()
	out, err := book.NewStreamWriter("Sheet1")
	if err != nil {
		return err
	}
	if err = fill(out); err != nil {
		return err
	}
	if err = out.Flush(); err != nil {
		return err
	}
	return book.SaveAs(path)
}

func putRow(out *excelize.StreamWriter, n int, values []string) error {
	cells := make([]any, len(values))
	for i, v := range values {
		cells[i] = v
	}
	return out.SetRow(fmt.Sprintf("A%d", n), cells)
}

func makePart(page int, rows [][]string, dir string) (exportPart, error) {
	p := exportPart{page: page}
	h := sha256.New()
	enc := json.NewEncoder(h)
	for _, row := range rows {
		if len(row) == 0 {
			return p, errExport
		}
		p.ids = append(p.ids, row[0])
		if err := enc.Encode(row); err != nil {
			return p, err
		}
	}
	copy(p.hash[:], h.Sum(nil))
	if dir == "" {
		return p, nil
	}
	path := partPath(dir, page)
	err := WriteExportBook(path, func(out *excelize.StreamWriter) error {
		for i, row := range rows {
			if err := putRow(out, i+1, row[1:]); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return p, err
	}
	info, err := os.Stat(path)
	if err == nil {
		p.size = info.Size()
	}
	return p, err
}

func appendPart(out *excelize.StreamWriter, path string, start, count int) error {
	f, err := excelize.OpenFile(path)
	if err != nil {
		return err
	}
	defer f.Close()
	rows, err := f.Rows("Sheet1")
	if err != nil {
		return err
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		values, e := rows.Columns()
		if e != nil {
			return e
		}
		if e = putRow(out, start+n, values); e != nil {
			return e
		}
		n++
	}
	if n != count {
		return errExport
	}
	return rows.Error()
}

func mergeBooks(dir string, fields []ExportColumn, total, size int) error {
	return WriteExportBook(filepath.Join(dir, "result.xlsx"), func(out *excelize.StreamWriter) error {
		header := make([]string, len(fields))
		for i, c := range fields {
			header[i] = c.Name
		}
		if err := putRow(out, 1, header); err != nil {
			return err
		}
		for offset := 0; offset < total; offset += size {
			path := partPath(dir, offset/size+1)
			if err := appendPart(out, path, offset+2, min(size, total-offset)); err != nil {
				return err
			}
			if err := os.Remove(path); err != nil {
				return err
			}
		}
		return nil
	})
}

type exportBatch struct {
	total, size, workers int
	maxBytes             int64
	fetch                func(int, int) ([][]string, error)
}

// Empty dir verifies the current query without creating another workbook.
func (b exportBatch) run(dir string, progress func(int) error) (string, error) {
	ctx, cancel := context.WithCancel(context.Background())
	pages := (b.total + b.size - 1) / b.size
	results := make(chan exportPart)
	var wg sync.WaitGroup
	defer func() { cancel(); wg.Wait() }()
	workers := min(pages, b.workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(first int) {
			defer wg.Done()
			send := func(p exportPart) {
				select {
				case results <- p:
				case <-ctx.Done():
				}
			}
			defer func() {
				if recover() != nil {
					send(exportPart{err: errExport})
				}
			}()
			for page := first; page <= pages && ctx.Err() == nil; page += workers {
				rows, err := b.fetch(page, b.size)
				if err != nil || len(rows) != min(b.size, b.total-(page-1)*b.size) {
					send(exportPart{err: errExport})
					return
				}
				p, err := makePart(page, rows, dir)
				p.err = err
				send(p)
				if err != nil {
					return
				}
			}
		}(i + 1)
	}
	seen := make(map[string]bool, b.total)
	hashes := make([][32]byte, pages)
	var used int64
	for range pages {
		p := <-results
		if p.err != nil {
			return "", p.err
		}
		used += p.size
		if used > b.maxBytes {
			return "", errExport
		}
		for _, id := range p.ids {
			if seen[id] {
				return "", errExport
			}
			seen[id] = true
		}
		hashes[p.page-1] = p.hash
		if progress != nil {
			if err := progress(len(seen)); err != nil {
				return "", err
			}
		}
	}
	h := sha256.New()
	for _, v := range hashes {
		h.Write(v[:])
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
