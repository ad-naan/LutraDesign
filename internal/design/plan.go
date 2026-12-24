// Package design validates pure, versioned design jobs. It has no I/O or SDK dependencies.
package design

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"
)

type Target struct {
	FileKey string `json:"fileKey"`
	NodeID  string `json:"nodeId"`
}

var (
	nodePattern   = regexp.MustCompile(`^[0-9]+:[0-9]+$`)
	localePattern = regexp.MustCompile(`^[a-zA-Z]{2,3}(-[A-Za-z0-9]{2,8}){0,3}$`)
	markerPattern = regexp.MustCompile(`\{\{[^{}]+\}\}|\$?\{[a-zA-Z_][a-zA-Z_0-9.]*\}|%([0-9]+\$)?[sdf]`)
)

func ParseTarget(raw string) (Target, error) {
	u, e := url.Parse(strings.TrimSpace(raw))
	if e == nil && u.Scheme == "wd" && u.User == nil && u.RawQuery == "" && u.Fragment == "" && ValidKey(u.Host) && nodePattern.MatchString(strings.TrimPrefix(u.Path, "/")) {
		return Target{u.Host, strings.TrimPrefix(u.Path, "/")}, nil
	}
	return Target{}, fmt.Errorf("请在 Figma 选中目标图层并重新读取选区")
}

type Source struct {
	URL    string `json:"url" jsonschema:"Use the wd:// URL from lutradesign_selection"`
	PageID string `json:"pageId"`
	Name   string `json:"name"`
}
type Row struct {
	ID           string            `json:"id" jsonschema:"Original text node ID"`
	Text         string            `json:"text" jsonschema:"Exact original text including whitespace"`
	Translations map[string]string `json:"translations" jsonschema:"Target locale to translated copy. Repeat original for unchanged copy."`
}
type Job struct {
	Source     Source   `json:"source"`
	Locales    []string `json:"locales"`
	Rows       []Row    `json:"rows"`
	AdaptFonts *bool    `json:"adaptFonts,omitempty" jsonschema:"Default true for team fonts on translated unbound text. Set false to preserve original fonts."`
}
type Variant struct {
	Locale string `json:"locale"`
	Key    string `json:"key"`
}
type Plan struct {
	Version    int       `json:"version"`
	Target     Target    `json:"target"`
	PageID     string    `json:"pageId"`
	Name       string    `json:"name"`
	Rows       []Row     `json:"rows"`
	Variants   []Variant `json:"variants"`
	AdaptFonts bool      `json:"adaptFonts,omitempty"`
}

func markers(s string) string {
	a := markerPattern.FindAllString(s, -1)
	sort.Strings(a)
	return strings.Join(a, "\x00")
}

func Prepare(job Job) (Plan, error) {
	t, e := ParseTarget(job.Source.URL)
	if e != nil {
		return Plan{}, e
	}
	if !nodePattern.MatchString(job.Source.PageID) || strings.TrimSpace(job.Source.Name) == "" {
		return Plan{}, fmt.Errorf("缺少页面编号或画板名称，请重新读取画板")
	}
	if len(job.Rows) < 1 || len(job.Rows) > 100 || len(job.Locales) < 1 || len(job.Locales) > 8 {
		return Plan{}, fmt.Errorf("一次处理 1–100 个文本图层和 1–8 种语言，请按语言或画板拆分")
	}
	seen := map[string]bool{}
	for _, l := range job.Locales {
		if !localePattern.MatchString(l) || seen[strings.ToLower(l)] {
			return Plan{}, fmt.Errorf("语言代码无效或重复，请使用 th、en、zh-CN 等代码")
		}
		seen[strings.ToLower(l)] = true
	}
	ids := map[string]bool{}
	rows := append([]Row(nil), job.Rows...)
	sort.Slice(rows, func(i, j int) bool { return rows[i].ID < rows[j].ID })
	for _, r := range rows {
		if !nodePattern.MatchString(r.ID) || ids[r.ID] || strings.TrimSpace(r.Text) == "" {
			return Plan{}, fmt.Errorf("原文为空、图层重复或编号无效，请重新读取画板")
		}
		ids[r.ID] = true
		if len(r.Translations) != len(job.Locales) {
			return Plan{}, fmt.Errorf("图层 %s 译文数量不匹配", r.ID)
		}
		for _, l := range job.Locales {
			s := r.Translations[l]
			if strings.TrimSpace(s) == "" || markers(r.Text) != markers(s) {
				return Plan{}, fmt.Errorf("图层 %s 的 %s 译文为空或占位符不一致", r.ID, l)
			}
		}
	}
	p := Plan{Version: 1, Target: t, PageID: job.Source.PageID, Name: job.Source.Name, Rows: rows, AdaptFonts: job.AdaptFonts == nil || *job.AdaptFonts}
	// Per-variant identity survives reordering and retries of a subset of locales.
	for _, l := range job.Locales {
		h := sha256.New()
		enc := json.NewEncoder(h)
		enc.Encode([]string{"v1", t.NodeID, p.PageID, p.Name, l})
		if p.AdaptFonts {
			enc.Encode("team-fonts-v1")
		}
		for _, r := range rows {
			enc.Encode([]string{r.ID, r.Text, r.Translations[l]})
		}
		p.Variants = append(p.Variants, Variant{l, fmt.Sprintf("%x", h.Sum(nil)[:10])})
	}
	return p, nil
}
