package platform

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

type Table struct {
	mu   sync.Mutex
	rows map[string]map[string]any
}

func NewTable() *Table {
	return &Table{rows: map[string]map[string]any{}}
}

func (t *Table) Create(prefix string, data map[string]any) map[string]any {
	t.mu.Lock()
	defer t.mu.Unlock()

	row := cloneMap(data)
	row["id"] = NewID(prefix)
	row["created_at"] = time.Now().UTC().Format(time.RFC3339Nano)
	t.rows[row["id"].(string)] = row
	return cloneMap(row)
}

func (t *Table) List() []map[string]any {
	t.mu.Lock()
	defer t.mu.Unlock()

	rows := make([]map[string]any, 0, len(t.rows))
	for _, row := range t.rows {
		rows = append(rows, cloneMap(row))
	}
	return rows
}

func (t *Table) Update(id string, data map[string]any) (map[string]any, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()

	row, ok := t.rows[id]
	if !ok {
		return nil, false
	}
	for key, value := range data {
		row[key] = value
	}
	row["updated_at"] = time.Now().UTC().Format(time.RFC3339Nano)
	return cloneMap(row), true
}

func NewID(prefix string) string {
	buffer := make([]byte, 6)
	_, _ = rand.Read(buffer)
	return prefix + "_" + hex.EncodeToString(buffer)
}

func cloneMap(input map[string]any) map[string]any {
	output := make(map[string]any, len(input))
	for key, value := range input {
		output[key] = value
	}
	return output
}
