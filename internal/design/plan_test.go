package design

import (
	"strings"
	"testing"
)

func sample() Job {
	return Job{Source: Source{"wd://0123456789abcdef0123456789abcdef/1:2", "1:0", "横幅"}, Locales: []string{"en", "th"}, Rows: []Row{
		{"1:8", "你好 {{name}}", map[string]string{"en": "Hi {{name}}", "th": "สวัสดี {{name}}"}},
		{"1:3", "免费", map[string]string{"en": "Free", "th": "ฟรี"}},
	}}
}
func TestSelection(t *testing.T) {
	for _, s := range []string{"wd://0123456789abcdef0123456789abcdef/1:2", "wd://0123456789abcdef0123456789abcdef/1%3A2"} {
		if a, err := ParseTarget(s); err != nil || a != (Target{"0123456789abcdef0123456789abcdef", "1:2"}) {
			t.Fatal(a, err)
		}
	}
	for _, s := range []string{"wd://bad/1:2", sample().Source.URL + "?x=1", "https://figma.com/design/abc?node-id=1-2", "https://figma.com.evil.com/file/key?node-id=1-2", "https://alice@figma.com/file/key?node-id=1-2", "https://figma.com/design/abc/branch/key?node-id=1-2", "https://figma.com/file/a", "https://figma.com/file/a?node-id=1-2&node-id=3-4", "http://www.figma.com/file/key?node-id=1-2"} {
		if _, err := ParseTarget(s); err == nil {
			t.Fatal(s)
		}
	}
}
func TestValidation(t *testing.T) {
	for _, mutate := range []func(*Job){
		func(j *Job) { j.Locales[0] = "TH" },
		func(j *Job) { j.Rows[0].ID = j.Rows[1].ID },
		func(j *Job) { j.Rows[0].Translations["en"] = "Hi {name}" },
		func(j *Job) { j.Rows[0].Translations["en"] = "Hi {{name}} {{name}}" },
		func(j *Job) { delete(j.Rows[0].Translations, "th") },
		func(j *Job) { j.Rows[1].Translations["en"] = "  " },
		func(j *Job) { j.Rows = nil },
	} {
		j := sample()
		mutate(&j)
		if _, e := Prepare(j); e == nil {
			t.Errorf("invalid job accepted: %#v", j)
		}
	}
}
func TestVariantIdentity(t *testing.T) {
	j := sample()
	p, e := Prepare(j)
	if e != nil {
		t.Fatal(e)
	}
	j.Rows[0], j.Rows[1] = j.Rows[1], j.Rows[0]
	j.Source.URL = "wd://aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa/1:2"
	j.Locales = j.Locales[:1]
	for _, r := range j.Rows {
		delete(r.Translations, "th")
	}
	q, e := Prepare(j)
	if e != nil || q.Variants[0] != p.Variants[0] {
		t.Fatal("unstable key", e)
	}
	preserve := false
	j.AdaptFonts = &preserve
	adapted, _ := Prepare(j)
	if adapted.Variants[0].Key == q.Variants[0].Key {
		t.Fatal("font choices must have different keys")
	}
	j.AdaptFonts = nil
	j.Rows[0].Translations["en"] = "Free trial"
	next, _ := Prepare(j)
	if next.Variants[0].Key == p.Variants[0].Key {
		t.Fatal("missed change")
	}
	if strings.Contains(next.Target.FileKey, "secret") {
		t.Fatal("query retained")
	}
}
