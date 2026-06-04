package platform

import "testing"

func TestTableCreateListUpdate(t *testing.T) {
	table := NewTable()

	row := table.Create("usr", map[string]any{"email": "passenger@example.com"})
	if row["id"] == "" {
		t.Fatal("expected row id")
	}

	rows := table.List()
	if len(rows) != 1 {
		t.Fatalf("expected 1 row, got %d", len(rows))
	}

	updated, ok := table.Update(row["id"].(string), map[string]any{"role": "passenger"})
	if !ok {
		t.Fatal("expected update to succeed")
	}
	if updated["role"] != "passenger" {
		t.Fatalf("expected updated role, got %v", updated["role"])
	}
}
