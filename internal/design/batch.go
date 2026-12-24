package design

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Patch uses pointers for fields whose explicit zero is meaningful.
type Patch struct {
	Path      string            `json:"path,omitempty" jsonschema:"Replacement VECTOR path data. M/L/C/Q/Z etc, no markup."`
	Rotation  *float64          `json:"rotation,omitempty"`
	Variants  map[string]string `json:"variants,omitempty" jsonschema:"Only for a direct editable INSTANCE. Switch native variant properties on the copy. Submit this as its only edit."`
	ID        string            `json:"id" jsonschema:"Source node ID from audit, including the frame itself if desired"`
	Name      string            `json:"name,omitempty"`
	Original  *string           `json:"original,omitempty" jsonschema:"Required exact source text for a text replacement"`
	Text      *string           `json:"text,omitempty"`
	Fill      string            `json:"fill,omitempty" jsonschema:"Solid #RRGGBB, replaces only one unbound solid paint"`
	Stroke    string            `json:"stroke,omitempty"`
	ImageFrom string            `json:"imageFrom,omitempty" jsonschema:"Source node with one image fill within the same frame"`
	ImageRef  string            `json:"imageRef,omitempty" jsonschema:"From lutradesign_image. Replace an unbound single solid or image on a copy."`
	Fit       string            `json:"fit,omitempty" jsonschema:"FILL or FIT for image replacement"`
	Opacity   *float64          `json:"opacity,omitempty"`
	Visible   *bool             `json:"visible,omitempty"`
	Radius    *float64          `json:"radius,omitempty"`
	Gap       *float64          `json:"gap,omitempty"`
	Padding   *float64          `json:"padding,omitempty"`
	FontSize  *float64          `json:"fontSize,omitempty"`
	Width     *float64          `json:"width,omitempty"`
	Height    *float64          `json:"height,omitempty"`
	X         *float64          `json:"x,omitempty"`
	Y         *float64          `json:"y,omitempty"`
}
type Output struct {
	Structure []Structure `json:"structure,omitempty" jsonschema:"Ordered structural edits on a new copy, applied after property edits."`
	Label     string      `json:"label"`
	Width     int         `json:"width,omitempty"`
	Height    int         `json:"height,omitempty"`
	Mode      string      `json:"mode,omitempty" jsonschema:"layout uses existing constraints and Auto Layout; scale requires same aspect ratio"`
	Edits     []Patch     `json:"edits,omitempty"`
}
type Batch struct {
	Source  Source   `json:"source"`
	Outputs []Output `json:"outputs"`
}
type CopyPlan struct {
	Output
	Key string `json:"key"`
}
type BatchPlan struct {
	Target  Target     `json:"target"`
	PageID  string     `json:"pageId"`
	Name    string     `json:"name"`
	Outputs []CopyPlan `json:"outputs"`
}

var color = regexp.MustCompile("^#[0-9a-fA-F]{6}$")

func between(v *float64, min, max float64) bool { return v == nil || (*v >= min && *v <= max) }
func (p Patch) validate(root string) error {
	if p.Path != "" && (len(p.Path) > 32000 || !pathData.MatchString(p.Path)) || !between(p.Rotation, -180, 180) || len(p.Name) > 240 {
		return fmt.Errorf("图层路径、角度或名称不合法")
	}
	if p.Variants != nil && (!validVariants(p.Variants) || !reflect.DeepEqual(p, Patch{ID: p.ID, Variants: p.Variants})) {
		return fmt.Errorf("实例只允许独立切换变体属性")
	}
	if !nodePattern.MatchString(p.ID) || reflect.DeepEqual(p, Patch{ID: p.ID}) {
		return fmt.Errorf("需要有效的源图层编号和变更内容")
	}
	if p.ID == root && (p.X != nil || p.Y != nil || p.Name != "" || p.Width != nil || p.Height != nil) {
		return fmt.Errorf("画板名称和尺寸请通过输出项设置，位置自动安排")
	}
	if (p.Original == nil) != (p.Text == nil) || p.Text != nil && (strings.TrimSpace(*p.Text) == "" || markers(*p.Original) != markers(*p.Text)) {
		return fmt.Errorf("需要原文和非空替换文字，且占位符必须一致")
	}
	if p.Fill != "" && !color.MatchString(p.Fill) || p.Stroke != "" && !color.MatchString(p.Stroke) {
		return fmt.Errorf("颜色须为 #RRGGBB")
	}
	if p.ImageFrom != "" && (!nodePattern.MatchString(p.ImageFrom) || p.Fill != "") || p.ImageRef != "" && (!imageRef.MatchString(p.ImageRef) || p.Fill != "" || p.ImageFrom != "") || p.Fit != "" && (p.ImageFrom == "" && p.ImageRef == "" || !one(p.Fit, "FIT", "FILL")) {
		return fmt.Errorf("图片来源或缩放方式无效")
	}
	if !between(p.Opacity, 0, 1) || !between(p.Radius, 0, 10000) || !between(p.Gap, 0, 10000) || !between(p.Padding, 0, 10000) || !between(p.FontSize, 1, 1000) || !between(p.Width, 1, 16384) || !between(p.Height, 1, 16384) || !between(p.X, -100000, 100000) || !between(p.Y, -100000, 100000) {
		return fmt.Errorf("图层参数超出范围")
	}
	return nil
}
func PlanCopies(b Batch) (BatchPlan, error) {
	t, e := ParseTarget(b.Source.URL)
	if e != nil {
		return BatchPlan{}, e
	}
	if !nodePattern.MatchString(b.Source.PageID) || strings.TrimSpace(b.Source.Name) == "" || len(b.Outputs) < 1 || len(b.Outputs) > 24 {
		return BatchPlan{}, fmt.Errorf("请核对来源，每批支持 1–24 个版本")
	}
	p := BatchPlan{Target: t, Name: b.Source.Name, PageID: b.Source.PageID}
	names := map[string]bool{}
	for _, v := range b.Outputs {
		v.Label = strings.TrimSpace(v.Label)
		label := strings.ToLower(v.Label)
		if label == "" || len(v.Label) > 160 || names[label] || strings.ContainsAny(label, "\n\r\x00") {
			return BatchPlan{}, fmt.Errorf("版本名重复、为空或过长")
		}
		names[label] = true
		if v.Mode == "" {
			v.Mode = "layout"
		}
		if v.Mode != "layout" && v.Mode != "scale" || v.Width < 0 || v.Height < 0 || v.Width > 16384 || v.Height > 16384 || (v.Width == 0) != (v.Height == 0) || v.Mode == "scale" && v.Width == 0 || len(v.Edits) > 100 {
			return BatchPlan{}, fmt.Errorf("%s 的尺寸、模式或图层数量无效", v.Label)
		}
		if err := checkStructure(v.Structure); err != nil {
			return BatchPlan{}, err
		}
		v.Edits = append([]Patch(nil), v.Edits...)
		sort.Slice(v.Edits, func(i, j int) bool { return v.Edits[i].ID < v.Edits[j].ID })
		for i, a := range v.Edits {
			if i > 0 && v.Edits[i-1].ID == a.ID {
				return BatchPlan{}, fmt.Errorf("同一图层的变更请合并")
			}
			if e := a.validate(t.NodeID); e != nil {
				return BatchPlan{}, fmt.Errorf("%s / %s：%w", v.Label, a.ID, e)
			}
		}
		data, err := json.Marshal([]any{"copies-v1", t.NodeID, p.PageID, p.Name, v})
		if err != nil {
			return BatchPlan{}, err
		}
		h := sha256.Sum256(data)
		p.Outputs = append(p.Outputs, CopyPlan{v, fmt.Sprintf("%x", h[:10])})
	}
	return p, nil
}

type Table struct {
	Source    Source            `json:"source"`
	CSV       string            `json:"csv" jsonschema:"CSV or TSV. Header label,width,height,ID,... then one output per row. Width and height are optional as a pair. Column IDs identify source text layers."`
	Originals map[string]string `json:"originals" jsonschema:"Text layer ID to exact original text obtained from audit"`
}

func FromTable(t Table) (Batch, error) {
	if len(t.CSV) > 250000 {
		return Batch{}, fmt.Errorf("表格过大，请拆分")
	}
	reader := csv.NewReader(strings.NewReader(strings.TrimPrefix(t.CSV, "\ufeff")))
	if strings.Contains(strings.SplitN(t.CSV, "\n", 2)[0], "\t") {
		reader.Comma = '\t'
	}
	header, e := reader.Read()
	if e != nil || len(header) < 2 || header[0] != "label" {
		return Batch{}, fmt.Errorf("首列需要版本名称 label")
	}
	start := 1
	if header[1] == "width" && len(header) >= 3 && header[2] == "height" {
		start = 3
	}
	for _, id := range header[start:] {
		if _, ok := t.Originals[id]; !ok {
			return Batch{}, fmt.Errorf("缺少图层 %s 原文", id)
		}
	}
	batch := Batch{Source: t.Source}
	for line := 2; ; line++ {
		record, e := reader.Read()
		if e == io.EOF {
			break
		}
		if e != nil || line > 25 {
			return Batch{}, fmt.Errorf("请检查第 %d 行的列数，最多 24 条数据", line)
		}
		v := Output{Label: record[0]}
		if start == 3 {
			w, we := strconv.Atoi(record[1])
			h, he := strconv.Atoi(record[2])
			if we != nil || he != nil || w <= 0 || h <= 0 {
				return Batch{}, fmt.Errorf("第 %d 行尺寸无效", line)
			}
			v.Width = w
			v.Height = h
		}
		for i, id := range header[start:] {
			original := t.Originals[id]
			value := record[start+i]
			v.Edits = append(v.Edits, Patch{ID: id, Original: &original, Text: &value})
		}
		batch.Outputs = append(batch.Outputs, v)
	}
	return batch, nil
}
