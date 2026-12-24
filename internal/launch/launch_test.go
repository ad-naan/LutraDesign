package launch

import "testing"

func TestLaunchResults(t *testing.T) {
	for _, s := range []string{"running|A", "started|A", "imported|A"} {
		v, e := parse(s, "A")
		if e != nil || v.Document != "A" {
			t.Fatal(s, e)
		}
	}
	for _, s := range []string{"running|B", "started|", "picker 13 44|A", "no_window", "started|A\n", "import", "permission", "mismatch", "dialog"} {
		if _, e := parse(s, "A"); e == nil {
			t.Fatal("accepted", s)
		}
	}
}
