package design

import "testing"

func TestCompoundLink(t *testing.T) {
	s := exampleScene()
	s.Layers = []Layer{
		{Key: "base", Name: "Base", Kind: "FRAME", Width: 100, Height: 100},
		{Key: "one", Name: "One", Kind: "RECTANGLE", Parent: "base", Width: 30, Height: 30, Fill: "#111111"},
		{Key: "two", Name: "Two", Kind: "ELLIPSE", Parent: "base", Width: 20, Height: 20, Fill: "#ffffff"},
	}
	a, err := PlanScene(s)
	if err != nil {
		t.Fatal(err)
	}
	s.Compounds = []Compound{{Key: "button", Operation: "SUBTRACT", Name: "Button", Inputs: []string{"one", "two"}}}
	s.Links = []Link{{Key: "button", Action: "NAVIGATE", Trigger: "ON_CLICK", DestinationID: "1:2", Transition: "DISSOLVE", Milliseconds: 200}}
	b, err := PlanScene(s)
	if err != nil || a["key"] == b["key"] {
		t.Fatal(err)
	}
	for _, mutate := range []func(*Scene){
		func(q *Scene) { q.Compounds[0].Inputs = []string{"two", "two"} },
		func(q *Scene) { q.Compounds[0].Inputs = []string{"two", "base"} },
		func(q *Scene) { q.Links[0].Key = "two" },
		func(q *Scene) { q.Links[0].DestinationID = "https://example.com" },
		func(q *Scene) { q.Links[0].Milliseconds = 0 },
		func(q *Scene) { q.Links = append(q.Links, q.Links[0]) },
		func(q *Scene) { q.Layers[1].TextStyleID = "abc" },
		func(q *Scene) { q.Layers[1].NumberVariables = map[string]string{"click": "VariableID:1:2"} },
	} {
		q := s
		q.Layers = append([]Layer(nil), s.Layers...)
		q.Links = append([]Link(nil), s.Links...)
		q.Compounds = append([]Compound(nil), s.Compounds...)
		mutate(&q)
		if _, err := PlanScene(q); err == nil {
			t.Fatal(q)
		}
	}
}
func TestOriginalGuard(t *testing.T) {
	src := Source{URL: "wd://0123456789abcdef0123456789abcdef/2:2", PageID: "1:2", Name: "Card"}
	q := EditJob{Source: src, Edits: []Patch{{ID: "2:3", Fill: "#000000"}}, Revisions: map[string]string{"2:3": "0123456789abcdef"}}
	if _, e := PlanEdit(q); e == nil {
		t.Fatal("implicit edit")
	}
	q.InPlace = true
	if _, e := PlanEdit(q); e != nil {
		t.Fatal(e)
	}
	q.Revisions["2:3"] = ""
	if _, e := PlanEdit(q); e == nil {
		t.Fatal("unguarded edit")
	}
	styles := Styles{Source: src, Items: []StyleSpec{{"2:3", "TEXT", "Title"}}}
	if _, e := PlanStyles(styles); e != nil {
		t.Fatal(e)
	}
	styles.Items = append(styles.Items, styles.Items[0])
	if _, e := PlanStyles(styles); e == nil {
		t.Fatal("repeated name")
	}
}
