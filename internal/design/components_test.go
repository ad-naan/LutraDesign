package design

import (
	"strings"
	"testing"
)

func TestNativeVariants(t *testing.T) {
	key := strings.Repeat("a", 32)
	url := "wd://" + key + "/1:1"
	a := ComponentItem{url, map[string]string{"State": "On", "Size": "S"}}
	b := ComponentItem{url, map[string]string{"State": "Off", "Size": "S"}}
	j := ComponentJob{FileKey: key, Document: "Mock", PageID: "0:1", Name: "Switch", Columns: 2, Items: []ComponentItem{a, b}}
	p, e := PlanComponents(j)
	if e != nil {
		t.Fatal(e)
	}
	if p["items"].([]componentSource)[0].Name != "Size=S, State=On" {
		t.Fatal(p)
	}
	j.Interactions = []Interaction{{1, 2, "ON_CLICK", 200}, {2, 1, "ON_CLICK", 200}}
	if q, e := PlanComponents(j); e != nil || q["key"] == p["key"] {
		t.Fatal(q, e)
	}
	for _, bad := range []Interaction{{1, 2, "ON_CLICK", 1}, {1, 1, "ON_HOVER", 100}, {3, 1, "ON_PRESS", 0}, {2, 1, "OPEN_URL", 0}} {
		j.Interactions[1] = bad
		if _, e := PlanComponents(j); e == nil {
			t.Fatal(bad)
		}
	}
	j.Interactions = nil
	for _, invalid := range []ComponentItem{a, {url, nil}, {url, map[string]string{"Size": "L", "Other": "On"}}, {url, map[string]string{"Size": "X,Y", "State": "Off"}}, {"wd://" + strings.Repeat("b", 32) + "/1:1", b.Properties}} {
		j.Items[1] = invalid
		if _, e := PlanComponents(j); e == nil {
			t.Fatal(invalid)
		}
	}
}
func TestAssetLayer(t *testing.T) {
	ref := strings.Repeat("a", 64)
	l := Layer{Kind: "RECTANGLE", Key: "art", Name: "Art", Width: 10, Height: 10, ImageRef: ref, Fit: "FIT"}
	if e := l.check(); e != nil {
		t.Fatal(e)
	}
	l.Fill = "#000000"
	if l.check() == nil {
		t.Fatal("conflicting fill")
	}
	for _, p := range []Patch{{ID: "1:2", ImageRef: ref, ImageFrom: "1:3"}, {ID: "1:2", ImageRef: "bad"}, {ID: "1:2", ImageRef: ref, Fit: "CROP"}} {
		if p.validate("1:1") == nil {
			t.Fatal(p)
		}
	}
}
func TestTokens(t *testing.T) {
	q := Tokens{FileKey: strings.Repeat("a", 32), Document: "Mock", PageID: "1:2", Name: "Theme", Modes: []string{"Day", "Night"}, Colors: map[string][]string{"Ink": {"#222222", "#ffffff"}}, Numbers: map[string][]float64{"Gap": {2, 4}}}
	if e := q.Check(); e != nil {
		t.Fatal(e)
	}
	q.Colors["Ink"] = []string{"#111111"}
	if q.Check() == nil {
		t.Fatal("missing value")
	}
	q.Colors["Ink"] = []string{"#111111", "bad"}
	if q.Check() == nil {
		t.Fatal("invalid color")
	}
}
