package setup

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

const testRuntime = "0.15.2"

func view(t *testing.T, p Paths) RuleView {
	t.Helper()
	v, e := p.Rules(testRuntime)
	must(t, e)
	return v
}
func runRules(t *testing.T, p Paths, action, path string, edits ...RuleEdit) ruleResult {
	t.Helper()
	r, e := p.ManageRules(RuleRequest{action, view(t, p).Revision, edits, path}, testRuntime, filepath.Join(p.Home, "Downloads"))
	must(t, e)
	return r.(ruleResult)
}
func TestRulesLifecycle(t *testing.T) {
	a, b := sandbox(t), sandbox(t)
	create := RuleEdit{"add", Rule{"活动海报", "主按钮圆角", "12 px"}}
	original := view(t, a)
	d := runRules(t, a, "save", "", create)
	if !d.Pending || d.Version != 0 || len(d.Rules) != 1 {
		t.Fatal(d)
	}
	if _, e := a.ManageRules(RuleRequest{"publish", original.Revision, nil, ""}, testRuntime, a.Home); e == nil {
		t.Fatal("stale revision")
	}
	if _, e := a.ManageRules(RuleRequest{"save", d.Revision, []RuleEdit{create}, ""}, testRuntime, a.Home); e == nil {
		t.Fatal("duplicate")
	}
	if runRules(t, a, "discard", "").Revision != original.Revision {
		t.Fatal("discard")
	}
	r1 := runRules(t, a, "publish", "", create)
	if r1.Pending || r1.Version != 1 || r1.Installer != "" || r1.Update == "" {
		t.Fatal(r1)
	}
	if runRules(t, a, "publish", "").Update != r1.Update {
		t.Fatal("non-idempotent publish")
	}
	if runRules(t, b, "preview", r1.Update).Incoming.Rules[0] != create.Rule || view(t, b).Version != 0 {
		t.Fatal("preview")
	}
	if runRules(t, b, "import", r1.Update).Revision != r1.Revision {
		t.Fatal("import")
	}
	change := RuleEdit{"replace", Rule{"活动海报", "主按钮圆角", "16 px"}}
	r2 := runRules(t, a, "publish", "", change)
	runRules(t, b, "save", "", RuleEdit{"add", Rule{"全局", "品牌色", "#202020"}})
	conflict := func() {
		t.Helper()
		rev := view(t, b).Revision
		_, e := b.ManageRules(RuleRequest{"import", rev, nil, r2.Update}, testRuntime, b.Home)
		if !errors.Is(e, ErrDiverged) || view(t, b).Revision != rev {
			t.Fatal("overwrote local edits", e)
		}
	}
	conflict()
	runRules(t, b, "publish", "")
	conflict()
	r3 := runRules(t, a, "publish", "", RuleEdit{"remove", Rule{"活动海报", "主按钮圆角", ""}})
	if len(r3.Rules) != 0 || r3.Version != 3 {
		t.Fatal("delete")
	}
	c := sandbox(t)
	runRules(t, c, "import", r1.Update)
	if runRules(t, c, "import", r3.Update).Version != 3 {
		t.Fatal("skip intermediate version")
	}
	must(t, os.WriteFile(r1.Update, []byte("changed"), 0600))
	if _, e := readEdition(r1.Update); !errors.Is(e, ErrRules) {
		t.Fatal("corrupt release accepted")
	}
}
func testKit(t *testing.T, dir string, r edition) (string, []byte) {
	k := kit{Runtime: testRuntime, Files: map[string]string{}}
	write := func(name string, b []byte) {
		f := filepath.Join(dir, filepath.FromSlash(name))
		must(t, os.MkdirAll(filepath.Dir(f), 0700))
		must(t, os.WriteFile(f, b, 0600))
	}
	for _, name := range kitFiles {
		write(name, []byte(name))
		k.Files[name] = hash([]byte(name))
	}
	index, _ := json.Marshal(k)
	write(teamIndex, index)
	data, _ := json.Marshal(r)
	write(teamRules, data)
	write("private.key", []byte("private"))
	name := winBinary
	if runtime.GOOS == "darwin" {
		name = macBinary
	}
	return filepath.Join(dir, filepath.FromSlash(name)), []byte(name)
}
func TestPortableKit(t *testing.T) {
	a, b := sandbox(t), sandbox(t)
	src, bin := testKit(t, t.TempDir(), initial().Published)
	must(t, a.InstallFrom(bin, nil, src, testRuntime))
	if !view(t, a).FullInstaller {
		t.Fatal("no installer")
	}
	r := runRules(t, a, "publish", "", RuleEdit{"add", Rule{"全局", "标题", "36 px"}})
	if runRules(t, a, "publish", "").Installer != r.Installer {
		t.Fatal("reissue")
	}
	fromFull, e := readEdition(r.Installer)
	must(t, e)
	fromLight, e := readEdition(r.Update)
	must(t, e)
	if fromFull.Digest != fromLight.Digest || filepath.Ext(r.Update) != ".zip" {
		t.Fatal("update differs from installer")
	}
	z, e := zip.OpenReader(r.Installer)
	must(t, e)
	defer z.Close()
	if len(z.File) != len(kitFiles)+2 {
		t.Fatal("unexpected files")
	}
	dest := t.TempDir()
	for _, file := range z.File {
		if file.Name == "private.key" || !filepath.IsLocal(file.Name) {
			t.Fatal("leaked asset")
		}
		if file.Name == macBinary && file.Mode().Perm()&0111 == 0 {
			t.Fatal("app not executable")
		}
		data, e := file.Open()
		must(t, e)
		f := filepath.Join(dest, file.Name)
		must(t, os.MkdirAll(filepath.Dir(f), 0700))
		bytes := make([]byte, file.UncompressedSize64)
		_, e = io.ReadFull(data, bytes)
		must(t, e)
		data.Close()
		must(t, os.WriteFile(f, bytes, 0600))
	}
	must(t, b.InstallFrom(bin, nil, filepath.Join(dest, string(bin)), testRuntime))
	if view(t, b).Revision != r.Revision {
		t.Fatal("lost release")
	}
	runRules(t, b, "publish", "", RuleEdit{"add", Rule{"全局", "正文", "16 px"}})
	old := view(t, b)
	if e = b.InstallFrom(bin, nil, filepath.Join(dest, string(bin)), testRuntime); !errors.Is(e, ErrDiverged) {
		t.Fatal("downgrade", e)
	}
	must(t, os.WriteFile(filepath.Join(b.kitDir(testRuntime), winBinary), []byte("tampered"), 0600))
	_, e = b.ManageRules(RuleRequest{"publish", old.Revision, []RuleEdit{{"add", Rule{"页面", "边距", "20px"}}}, ""}, testRuntime, b.Home)
	if !errors.Is(e, ErrKit) || view(t, b).Revision != old.Revision {
		t.Fatal("corrupt base did not fail safely", e)
	}
	must(t, b.Uninstall())
	if view(t, b).Revision != old.Revision {
		t.Fatal("lost user rules")
	}
}
