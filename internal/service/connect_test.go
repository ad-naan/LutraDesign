package service

import "testing"

func TestMatchDocument(t *testing.T) {
	a := map[string]any{"fileKey": "A", "document": "Title", "pluginVersion": "v", "available": true}
	b := map[string]any{"fileKey": "B", "document": "Other", "pluginVersion": "v", "available": true}
	list := map[string]any{"items": []map[string]any{a, b}}
	if k, e := matchDocument(list, "Other", "v"); e != nil || k != "B" {
		t.Fatal(k, e)
	}
	if k, e := matchDocument(list, "Unknown", "v"); e != nil || k != "" {
		t.Fatal("wrong file")
	}
	if _, e := matchDocument(list, "Other", "new"); e == nil {
		t.Fatal("stale version")
	}
	a["document"] = "Other"
	if _, e := matchDocument(list, "Other", "v"); e == nil {
		t.Fatal("duplicate titles")
	}
}
