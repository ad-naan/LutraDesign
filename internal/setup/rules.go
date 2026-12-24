package setup

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

//go:embed references/rules.md
var rulesGuide []byte

func (p Paths) rulesGuideChange(remove bool) (change, error) {
	path := filepath.Join(filepath.Dir(p.skill()), "references", "rules.md")
	old, e := read(path)
	if e != nil {
		return change{}, e
	}
	if old.exists && !ownedSkill(old.data) {
		return change{}, ErrConflict
	}
	var next state
	if !remove {
		next = state{[]byte(string(rulesGuide) + "\n<!-- LutraDesign " + hash(rulesGuide) + " -->\n"), 0600, true}
	}
	return change{path, old, next}, nil
}

// Rules are design data. They are never interpolated into SKILL.md or executable code.
type Rule struct {
	Scope string `json:"scope" jsonschema:"Design context such as 全局 or 活动海报"`
	Name  string `json:"name" jsonschema:"Stable name of one design property"`
	Value string `json:"value,omitempty" jsonschema:"Design guidance. Omit only when removing a rule."`
}
type RuleEdit struct {
	Op   string `json:"op" jsonschema:"add replace or remove"`
	Rule Rule   `json:"rule"`
}
type RuleRequest struct {
	Action   string     `json:"action" jsonschema:"save local draft, discard local draft, publish files, import a release, or preview an import"`
	Revision string     `json:"revision" jsonschema:"Exact revision from lutradesign_rules. Read again on conflict."`
	Edits    []RuleEdit `json:"edits,omitempty" jsonschema:"Atomic edits for save or publish. Other actions must omit."`
	Path     string     `json:"path,omitempty" jsonschema:"Only for preview or import. Absolute path to the user-provided Rules.zip, Team.zip or .lutradesign.json file."`
}
type edition struct {
	Format  string   `json:"format"`
	Parents []string `json:"parents"`
	Rules   []Rule   `json:"rules"`
	Digest  string   `json:"digest"`
}
type ledger struct {
	Published edition `json:"published"`
	Draft     []Rule  `json:"draft"`
}
type RuleView struct {
	Version       int    `json:"version"`
	Revision      string `json:"revision"`
	Pending       bool   `json:"pending"`
	Rules         []Rule `json:"rules"`
	FullInstaller bool   `json:"fullInstaller"`
}
type ruleResult struct {
	RuleView
	Update    string   `json:"update,omitempty"`
	Installer string   `json:"installer,omitempty"`
	Incoming  *edition `json:"incoming,omitempty"`
}

var ErrRules = errors.New("设计规范格式或校验值无效，请使用完整的 LutraDesign 规范包")
var ErrDiverged = errors.New("本地有未发布的修改或不同版本，已保留原规范。请先对比两个版本，再合并需要的规则")

const rulesFormat = "lutradesign/rules/1"

func digestOf(v any) string        { b, _ := json.Marshal(v); return hash(b) }
func (p edition) checksum() string { p.Digest = ""; return digestOf(p) }
func initial() ledger {
	p := edition{Format: rulesFormat, Parents: []string{}, Rules: []Rule{}}
	p.Digest = p.checksum()
	return ledger{Published: p}
}
func (b ledger) active() []Rule {
	if b.Draft != nil {
		return b.Draft
	}
	return b.Published.Rules
}
func (b ledger) view(full bool) RuleView {
	return RuleView{len(b.Published.Parents), digestOf(b), b.Draft != nil, b.active(), full}
}
func allowedText(s string, max int) bool {
	return s != "" && strings.TrimSpace(s) == s && utf8.RuneCountInString(s) <= max && strings.IndexFunc(s, unicode.IsControl) < 0
}
func same(a, b Rule) bool {
	return strings.EqualFold(a.Scope, b.Scope) && strings.EqualFold(a.Name, b.Name)
}
func validRules(list []Rule) bool {
	if list == nil || len(list) > 100 {
		return false
	}
	size := 0
	for i, r := range list {
		if !allowedText(r.Scope, 64) || !allowedText(r.Name, 80) || !allowedText(r.Value, 600) {
			return false
		}
		for _, prev := range list[:i] {
			if same(prev, r) {
				return false
			}
		}
		size += len(r.Scope) + len(r.Name) + len(r.Value)
	}
	return size <= 24000
}
func (p edition) valid() bool {
	if p.Format != rulesFormat || p.Parents == nil || len(p.Parents) > 4096 || !validRules(p.Rules) || p.checksum() != p.Digest {
		return false
	}
	if len(p.Parents) == 0 {
		return p.Digest == initial().Published.Digest
	}
	for _, d := range p.Parents {
		if len(d) != 64 || strings.Trim(d, "0123456789abcdef") != "" {
			return false
		}
	}
	return p.Parents[0] == initial().Published.Digest
}
func (b *ledger) adopt(p edition) error {
	if !p.valid() {
		return ErrRules
	}
	if p.Digest == b.Published.Digest {
		return nil
	}
	n := len(b.Published.Parents)
	if b.Draft != nil || len(p.Parents) <= n || p.Parents[n] != b.Published.Digest {
		return ErrDiverged
	}
	for i, parent := range b.Published.Parents {
		if p.Parents[i] != parent {
			return ErrDiverged
		}
	}
	b.Published = p
	return nil
}
func (b *ledger) edit(edits []RuleEdit) error {
	if len(edits) > 100 {
		return ErrRules
	}
	list := append([]Rule{}, b.active()...)
	for n, e := range edits {
		for _, prev := range edits[:n] {
			if same(prev.Rule, e.Rule) {
				return errors.New("同一范围内的同名规范请合并成一条修改")
			}
		}
		i := -1
		for j, r := range list {
			if same(r, e.Rule) {
				i = j
				break
			}
		}
		switch e.Op {
		case "add":
			if i >= 0 {
				return errors.New("已有同名规范，请核对后明确替换")
			}
			list = append(list, e.Rule)
		case "replace":
			if i < 0 {
				return errors.New("找不到要替换的规范")
			}
			list[i] = e.Rule
		case "remove":
			if i < 0 || e.Rule.Value != "" {
				return errors.New("移除时请只指定现有范围和名称")
			}
			list = append(list[:i], list[i+1:]...)
		default:
			return ErrRules
		}
	}
	if !validRules(list) {
		return errors.New("规范需有范围、名称和单行内容，每条最多 600 字，最多 100 条，总计 24 KB")
	}
	b.Draft = list
	if digestOf(list) == digestOf(b.Published.Rules) {
		b.Draft = nil
	}
	return nil
}
func (b *ledger) publish() error {
	if b.Draft == nil {
		if len(b.Published.Parents) == 0 {
			return errors.New("请先添加团队设计规范")
		}
		return nil
	}
	p := edition{Format: rulesFormat, Parents: append(b.Published.Parents, b.Published.Digest), Rules: b.Draft}
	p.Digest = p.checksum()
	if !p.valid() {
		return ErrRules
	}
	b.Published = p
	b.Draft = nil
	return nil
}
func strict(data []byte, out any) error {
	if len(data) > 1<<20 || !utf8.Valid(data) {
		return ErrRules
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if d.Decode(out) != nil || d.Decode(new(any)) != io.EOF {
		return ErrRules
	}
	return nil
}
func (p Paths) ruleFile() string { return filepath.Join(p.Codex, "lutradesign", "rules", "book.json") }
func (p Paths) book() (ledger, state, error) {
	old, e := read(p.ruleFile())
	if e != nil {
		return ledger{}, old, e
	}
	if !old.exists {
		return initial(), old, nil
	}
	var b ledger
	if strict(old.data, &b) != nil || !b.Published.valid() || b.Draft != nil && !validRules(b.Draft) {
		return ledger{}, old, ErrRules
	}
	return b, old, nil
}
func (p Paths) saveBook(b ledger, old state) change {
	data, _ := json.Marshal(b)
	return change{p.ruleFile(), old, state{data, 0600, true}}
}
func (p Paths) Rules(version string) (RuleView, error) {
	b, _, e := p.book()
	if e != nil {
		return RuleView{}, e
	}
	return b.view(p.hasKit(version)), nil
}
func readEdition(name string) (edition, error) {
	var r edition
	isZip := strings.EqualFold(filepath.Ext(name), ".zip")
	if !filepath.IsAbs(name) || (!isZip && !strings.HasSuffix(strings.ToLower(name), ".lutradesign.json")) {
		return r, ErrRules
	}
	st, e := os.Lstat(name)
	if e != nil || !st.Mode().IsRegular() || st.Size() > 512<<20 || !isZip && st.Size() > 1<<20 {
		return r, ErrRules
	}
	var data []byte
	if isZip {
		data, e = readZipRules(name)
	} else {
		data, e = os.ReadFile(name)
	}
	if e != nil || strict(data, &r) != nil || !r.valid() {
		return r, ErrRules
	}
	return r, nil
}
func (p Paths) ManageRules(q RuleRequest, version, folder string) (any, error) {
	if p.Codex == "" || !filepath.IsAbs(folder) {
		return nil, ErrConfig
	}
	// Serialize against both the installer and other MCP sessions.
	lock := filepath.Join(p.Codex, "lutradesign.install.lock")
	f, e := os.OpenFile(lock, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return nil, ErrUpdating
	}
	f.Close()
	defer os.Remove(lock)
	b, old, e := p.book()
	if e != nil {
		return nil, e
	}
	if q.Revision != digestOf(b) {
		return nil, errors.New("规范已变化，请重新读取并核对最新内容")
	}
	var result ruleResult
	if (q.Action == "import" || q.Action == "preview") != (q.Path != "") {
		return nil, ErrRules
	}
	if len(q.Edits) > 0 && q.Action != "save" && q.Action != "publish" {
		return nil, ErrRules
	}
	var verify func() error
	switch q.Action {
	case "save", "publish":
		if e = b.edit(q.Edits); e != nil {
			return nil, e
		}
		if q.Action == "publish" {
			if e = b.publish(); e != nil {
				return nil, e
			}
			staged, finish, cleanup, e := p.stageRelease(version, folder, b.Published)
			if e != nil {
				return nil, e
			}
			defer cleanup()
			result = staged
			verify = finish
		}
	case "discard":
		b.Draft = nil
	case "import", "preview":
		incoming, e := readEdition(q.Path)
		if e != nil {
			return nil, e
		}
		if q.Action == "preview" {
			return ruleResult{RuleView: b.view(p.hasKit(version)), Incoming: &incoming}, nil
		}
		if e = b.adopt(incoming); e != nil {
			return nil, e
		}
	default:
		return nil, fmt.Errorf("未知的规范操作")
	}
	if e = commitAll(verify, p.saveBook(b, old)); e != nil {
		return nil, e
	}
	result.RuleView = b.view(p.hasKit(version))
	return result, nil
}
