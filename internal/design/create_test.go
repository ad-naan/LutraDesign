package design

import "testing"

func TestAdvancedLayers(t *testing.T) {
	s := exampleScene()
	v := Layer{Key: "v", Kind: "VECTOR", Parent: "root", Width: 20, Height: 20, Name: "Icon", Fill: "#112233", Path: "M 0 0 L 10 10 Z", Horizontal: "FILL", Rotation: -20}
	s.Layers = append(s.Layers, v)
	if _, err := PlanScene(s); err != nil {
		t.Fatal(err)
	}
	for _, mutate := range []func(*Layer){
		func(l *Layer) { l.Path = "<svg/>" },
		func(l *Layer) { l.Shadow = &Shadow{Color: "#abcdef", Alpha: 2} },
		func(l *Layer) { l.Horizontal = "STRETCH" },
		func(l *Layer) { l.Rotation = 360 },
		func(l *Layer) { l.Variants = map[string]string{"Size": "L"} },
	} {
		s.Layers[2] = v
		mutate(&s.Layers[2])
		if _, err := PlanScene(s); err == nil {
			t.Fatal(s.Layers[2])
		}
	}
	p := Patch{ID: "1:2", Variants: map[string]string{"Size": "Large", "Theme": "Dark"}}
	if err := p.validate("1:1"); err != nil {
		t.Fatal(err)
	}
	p.Fill = "#abcdef"
	if p.validate("1:1") == nil {
		t.Fatal("mixed edits on instance")
	}
}

func exampleScene() Scene {
	return Scene{FileKey: "0123456789abcdef0123456789abcdef", Document: "Sample", PageID: "1:2", Layers: []Layer{
		{Key: "root", Name: "Card", Kind: "FRAME", Width: 400, Height: 200, Layout: "VERTICAL", Padding: []float64{12, 12, 12, 12}},
		{Key: "title", Parent: "root", Name: "Headline", Kind: "TEXT", Width: 260, Text: "你好"},
	}}
}
func TestScene(t *testing.T) {
	s := exampleScene()
	v, err := PlanScene(s)
	if err != nil {
		t.Fatal(err)
	}
	if v["layers"].([]Layer)[1].Family != "" || v["layers"].([]Layer)[1].Style != "Regular" || s.Layers[1].Family != "" {
		t.Fatal("font normalization")
	}
	s.Focus = true
	s.FileKey = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	v2, err := PlanScene(s)
	if err != nil || v["key"] != v2["key"] {
		t.Fatal("reconnect should not duplicate a scene")
	}
	s.Variant = "two"
	v2, _ = PlanScene(s)
	if v["key"] == v2["key"] {
		t.Fatal("variant should allow a distinct copy")
	}
}
func TestInvalidScene(t *testing.T) {
	zero := 0.0
	for i, f := range []func(*Scene){
		func(s *Scene) { s.Layers = nil },
		func(s *Scene) { s.Layers[1].Parent = "missing" },
		func(s *Scene) { s.Layers[1].Key = "root" },
		func(s *Scene) { s.Layers[0].Padding = []float64{2} },
		func(s *Scene) { s.Layers[1].X = &zero },
		func(s *Scene) { s.Layers[1].Fill = "bad" },
		func(s *Scene) { s.Layers[0].Kind = "TEXT" },
		func(s *Scene) { s.Layers[1].Height = 10 },
		func(s *Scene) { s.Layers[0].Width = 0 },
		func(s *Scene) { s.Document = "" },
		func(s *Scene) { s.Layers[1].Kind = "SCRIPT" },
	} {
		s := exampleScene()
		f(&s)
		if _, e := PlanScene(s); e == nil {
			t.Fatalf("accepted invalid case %d", i)
		}
	}
}
