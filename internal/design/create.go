package design

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// A flat, parent-first list avoids recursive schemas in model clients.
type Scene struct {
	Modes     map[string]string `json:"modes,omitempty" jsonschema:"Local collection id to explicit mode id on root frame"`
	Compounds []Compound        `json:"compounds,omitempty" jsonschema:"Combine sibling shapes after layer creation. Prior compound keys can be reused as inputs."`
	Links     []Link            `json:"links,omitempty" jsonschema:"Native prototype links from new layers to other active frames."`
	FileKey   string            `json:"fileKey" jsonschema:"Current session from selection"`
	Document  string            `json:"document" jsonschema:"Exact document name returned by selection"`
	PageID    string            `json:"pageId"`
	Layers    []Layer           `json:"layers" jsonschema:"Parent-first. First layer is the only root FRAME. Use explicit sizes in px except auto-height TEXT."`
	Focus     bool              `json:"focus,omitempty" jsonschema:"Reveal the new frame in the viewport"`
	Select    bool              `json:"select,omitempty" jsonschema:"Select the new frame only when requested"`
	Variant   string            `json:"variant,omitempty" jsonschema:"Only change when requesting a separate identical copy"`
}
type Layer struct {
	Runs            []Run             `json:"runs,omitempty" jsonschema:"Non-overlapping inline text styles ordered by UTF-16 start offset"`
	Gradient        *Gradient         `json:"gradient,omitempty"`
	Mask            string            `json:"mask,omitempty" jsonschema:"ALPHA, VECTOR or LUMINANCE. Place mask before masked siblings in a dedicated frame."`
	BlendMode       string            `json:"blendMode,omitempty"`
	Dashes          []float64         `json:"dashes,omitempty"`
	WindingRule     string            `json:"windingRule,omitempty"`
	Points          int               `json:"points,omitempty" jsonschema:"Required on STAR and POLYGON"`
	PaintStyleID    string            `json:"paintStyleId,omitempty" jsonschema:"Local PAINT style id from styles or library"`
	TextStyleID     string            `json:"textStyleId,omitempty" jsonschema:"Local TEXT style id"`
	EffectStyleID   string            `json:"effectStyleId,omitempty" jsonschema:"Local EFFECT style id"`
	GridStyleID     string            `json:"gridStyleId,omitempty" jsonschema:"Local GRID style id"`
	NumberVariables map[string]string `json:"numberVariables,omitempty" jsonschema:"Native property to local FLOAT variable ID. Width, height, itemSpacing, paddingLeft, paddingRight, paddingTop, paddingBottom, opacity, strokeWeight and individual corner radii."`
	ColorVariable   string            `json:"colorVariable,omitempty" jsonschema:"Local COLOR variable ID from tokens or library. Also supply a solid fallback fill."`
	Key             string            `json:"key" jsonschema:"Unique ASCII identifier"`
	Parent          string            `json:"parent,omitempty" jsonschema:"Earlier FRAME key, required except on root"`
	Kind            string            `json:"kind" jsonschema:"FRAME, RECTANGLE, ELLIPSE, VECTOR, STAR, POLYGON, INSTANCE or TEXT"`
	Path            string            `json:"path,omitempty" jsonschema:"VECTOR only. SVG path data starting with M, not markup."`
	Rotation        float64           `json:"rotation,omitempty" jsonschema:"Degrees from -180 to 180"`
	Shadow          *Shadow           `json:"shadow,omitempty"`
	Blur            float64           `json:"blur,omitempty"`
	Horizontal      string            `json:"horizontal,omitempty" jsonschema:"Free layout constraints MIN CENTER MAX STRETCH SCALE, or FILL inside auto layout"`
	Vertical        string            `json:"vertical,omitempty" jsonschema:"Same options as horizontal"`
	Variants        map[string]string `json:"variants,omitempty" jsonschema:"Native variant overrides on INSTANCE by exact axis and value"`
	ComponentID     string            `json:"componentId,omitempty" jsonschema:"Local COMPONENT id for INSTANCE, not set id. Omit both dimensions to keep native size."`
	Name            string            `json:"name"`
	X               *float64          `json:"x,omitempty" jsonschema:"Local x for free layout only"`
	Y               *float64          `json:"y,omitempty" jsonschema:"Local y for free layout only"`
	Width           float64           `json:"width,omitempty" jsonschema:"Width in px. Required except native size INSTANCE. Text wraps to this width."`
	Height          float64           `json:"height,omitempty" jsonschema:"Required except TEXT which always grows vertically"`
	Fill            string            `json:"fill,omitempty" jsonschema:"Hex #RRGGBB. Frames default transparent."`
	FillEnd         string            `json:"fillEnd,omitempty" jsonschema:"Optional bottom hex of a vertical gradient from fill"`
	ImageRef        string            `json:"imageRef,omitempty" jsonschema:"From lutradesign_image. Use instead of fill on shapes or frames."`
	Fit             string            `json:"fit,omitempty" jsonschema:"FILL crops or FIT contains the image"`
	Stroke          string            `json:"stroke,omitempty"`
	StrokeWidth     float64           `json:"strokeWidth,omitempty"`
	Radius          float64           `json:"radius,omitempty"`
	Opacity         *float64          `json:"opacity,omitempty"`
	Layout          string            `json:"layout,omitempty" jsonschema:"FRAME auto layout HORIZONTAL or VERTICAL. Omit for free layout."`
	Padding         []float64         `json:"padding,omitempty" jsonschema:"Auto layout only. Top right bottom left."`
	Gap             float64           `json:"gap,omitempty"`
	Main            string            `json:"main,omitempty" jsonschema:"Auto layout MIN CENTER MAX or SPACE_BETWEEN"`
	Cross           string            `json:"cross,omitempty" jsonschema:"Auto layout MIN CENTER MAX"`
	Clip            bool              `json:"clip,omitempty"`
	Text            string            `json:"text,omitempty"`
	Locale          string            `json:"locale,omitempty" jsonschema:"TEXT target language such as zh-CN ja ko vi th hi ur ar or ru. Omit family for automatic team fonts."`
	Family          string            `json:"family,omitempty" jsonschema:"Explicit font override from library. Omit to use team defaults."`
	Style           string            `json:"style,omitempty" jsonschema:"Font style e.g. Regular or Bold"`
	Size            float64           `json:"size,omitempty"`
	LineHeight      float64           `json:"lineHeight,omitempty" jsonschema:"Pixels"`
	Tracking        float64           `json:"tracking,omitempty" jsonschema:"Letter spacing in px"`
	Align           string            `json:"align,omitempty" jsonschema:"Text LEFT CENTER RIGHT"`
}

var layerKey = regexp.MustCompile("^[a-zA-Z][a-zA-Z0-9_-]{0,63}$")
var imageRef = regexp.MustCompile("^[a-f0-9]{64}$")

func one(v string, options ...string) bool {
	for _, s := range options {
		if s == v {
			return true
		}
	}
	return false
}

func (l *Layer) check() error {
	if err := l.detail(); err != nil {
		return err
	}
	if err := l.validateBindings(); err != nil {
		return err
	}
	if l.ColorVariable != "" && (l.Fill == "" || l.FillEnd != "" || !strings.HasPrefix(l.ColorVariable, "VariableID:") || len(l.ColorVariable) > 160) {
		return fmt.Errorf("请为本地颜色变量提供纯色填充")
	}
	if err := l.appearance(); err != nil {
		return err
	}
	if l.Variants != nil && (l.Kind != "INSTANCE" || !validVariants(l.Variants)) {
		return fmt.Errorf("请为实例提供有效变体属性")
	}
	if !layerKey.MatchString(l.Key) || strings.TrimSpace(l.Name) == "" || len(l.Name) > 240 || !one(l.Kind, "FRAME", "TEXT", "RECTANGLE", "ELLIPSE", "INSTANCE", "VECTOR", "STAR", "POLYGON") {
		return fmt.Errorf("图层标识、名称或类型无效")
	}
	if l.Kind == "INSTANCE" {
		if !nodePattern.MatchString(l.ComponentID) || l.Fill != "" || l.FillEnd != "" || l.Stroke != "" || l.ImageRef != "" || l.Fit != "" || l.Radius != 0 || l.StrokeWidth != 0 || l.Layout != "" || len(l.Padding) > 0 || l.Clip || l.Gap != 0 || l.Main != "" || l.Cross != "" || l.Text != "" || l.Family != "" || l.Style != "" || l.Size != 0 || l.Align != "" || l.LineHeight != 0 || l.Tracking != 0 {
			return fmt.Errorf("请引用本地组件，实例只支持名称、位置、尺寸与透明度")
		}
		if (l.Width != 0 || l.Height != 0) && (l.Width < 1 || l.Width > 16384 || l.Height < 1 || l.Height > 16384) || !between(l.X, -32768, 32768) || !between(l.Y, -32768, 32768) || !between(l.Opacity, 0, 1) {
			return fmt.Errorf("实例尺寸、位置或透明度无效")
		}
		return nil
	}
	if l.ComponentID != "" || l.Width < 1 || l.Width > 16384 || !between(l.X, -32768, 32768) || !between(l.Y, -32768, 32768) || !between(l.Opacity, 0, 1) {
		return fmt.Errorf("图层尺寸、位置或透明度无效")
	}
	if l.Kind == "TEXT" {
		if l.Height != 0 || strings.TrimSpace(l.Text) == "" || len(l.Text) > 8000 || !one(l.Align, "", "LEFT", "CENTER", "RIGHT") {
			return fmt.Errorf("请提供文字和宽度，文字高度由内容决定")
		}
		if l.Style == "" {
			l.Style = "Regular"
		}
		if l.Size == 0 {
			l.Size = 16
		}
		if l.Size < 1 || l.Size > 1000 || l.LineHeight < 0 || l.LineHeight > 2000 || l.Tracking < -100 || l.Tracking > 500 || len(l.Family) > 120 || len(l.Style) > 100 {
			return fmt.Errorf("字体或排版参数无效")
		}
		if l.Fill == "" {
			l.Fill = "#141821"
		}
	} else {
		if l.Height < 1 || l.Height > 16384 || l.Text != "" || l.Style != "" || l.Family != "" || l.Size != 0 || l.LineHeight != 0 || l.Tracking != 0 || l.Align != "" {
			return fmt.Errorf("请提供有效的宽高，仅文字层支持文字属性")
		}
		if l.Kind != "FRAME" && l.Fill == "" && l.Stroke == "" && l.ImageRef == "" && l.PaintStyleID == "" && l.Gradient == nil {
			return fmt.Errorf("形状至少需要填色或描边")
		}
	}
	if l.ImageRef != "" && (!imageRef.MatchString(l.ImageRef) || l.Fill != "" || l.Kind == "TEXT") || l.Fit != "" && (l.ImageRef == "" || !one(l.Fit, "FIT", "FILL")) {
		return fmt.Errorf("请检查图片引用、填充和缩放方式")
	}
	for _, c := range []string{l.Fill, l.FillEnd, l.Stroke} {
		if c != "" && !ValidColor(c) {
			return fmt.Errorf("请用 #RRGGBB 颜色")
		}
	}
	if l.FillEnd != "" && l.Fill == "" || l.StrokeWidth < 0 || l.StrokeWidth > 512 || l.StrokeWidth > 0 && l.Stroke == "" || l.Radius < 0 || l.Radius > 8192 || l.Radius > 0 && !one(l.Kind, "FRAME", "RECTANGLE") {
		return fmt.Errorf("渐变、描边或圆角设置无效")
	}
	if l.Kind != "FRAME" && (l.Layout != "" || l.Clip) {
		return fmt.Errorf("布局和裁剪仅可用于容器")
	}
	if l.Layout == "" {
		if len(l.Padding) > 0 || l.Main != "" || l.Cross != "" || l.Gap != 0 {
			return fmt.Errorf("请先开启自动布局")
		}
	} else {
		if !one(l.Layout, "HORIZONTAL", "VERTICAL") || !one(l.Main, "", "MIN", "MAX", "CENTER", "SPACE_BETWEEN") || !one(l.Cross, "", "MIN", "MAX", "CENTER") || l.Gap < 0 || l.Gap > 8192 {
			return fmt.Errorf("自动布局参数无效")
		}
		if len(l.Padding) != 0 {
			p := l.Padding
			if len(p) != 4 || p[0]+p[2] >= l.Height || p[1]+p[3] >= l.Width {
				return fmt.Errorf("请按上右下左填写内边距并留出内容空间")
			}
			for _, v := range p {
				if v < 0 {
					return fmt.Errorf("内边距不能为负")
				}
			}
		}
	}
	return nil
}

func PlanScene(s Scene) (map[string]any, error) {
	if !ValidKey(s.FileKey) || !nodePattern.MatchString(s.PageID) || strings.TrimSpace(s.Document) == "" {
		return nil, fmt.Errorf("请重新获取当前文件和页面")
	}
	if len(s.Layers) < 1 || len(s.Layers) > 200 || len(s.Variant) > 128 {
		return nil, fmt.Errorf("每次创建一个画板，最多 200 个图层")
	}
	known := map[string]Layer{}
	depth := map[string]int{}
	layers := append([]Layer(nil), s.Layers...)
	for i := range layers {
		l := &layers[i]
		if l.Locale != "" && (l.Kind != "TEXT" || !localePattern.MatchString(l.Locale)) {
			return nil, fmt.Errorf("第 %d 层的文字语言代码无效", i+1)
		}
		if err := l.check(); err != nil {
			return nil, fmt.Errorf("第 %d 层：%w", i+1, err)
		}
		if _, ok := known[l.Key]; ok {
			return nil, fmt.Errorf("重复图层标识 %s", l.Key)
		}
		if i == 0 {
			if l.Kind != "FRAME" || l.Parent != "" || l.X != nil || l.Y != nil || l.Horizontal != "" || l.Vertical != "" || l.Rotation != 0 {
				return nil, fmt.Errorf("第一层必须是独立画板，位置自动安排")
			}
		} else {
			parent, ok := known[l.Parent]
			if !ok || parent.Kind != "FRAME" {
				return nil, fmt.Errorf("请先声明 %s 的父容器", l.Key)
			}
			if parent.Layout != "" && (l.X != nil || l.Y != nil) {
				return nil, fmt.Errorf("%s 由自动布局定位，请省略坐标", l.Key)
			}
			depth[l.Key] = depth[l.Parent] + 1
			for _, v := range []string{l.Horizontal, l.Vertical} {
				if v != "" && ((v == "FILL") != (parent.Layout != "")) {
					return nil, fmt.Errorf("请按父容器布局设置约束")
				}
			}
			if depth[l.Key] > 12 {
				return nil, fmt.Errorf("容器嵌套不能超过 12 层")
			}
		}
		known[l.Key] = *l
	}
	if err := s.validateExtras(known); err != nil {
		return nil, err
	}
	seed := []any{"scene-v1", s.PageID, s.Variant, layers}
	if len(s.Modes) > 16 {
		return nil, fmt.Errorf("变量模式过多")
	}
	if len(s.Modes) > 0 {
		seed = append(seed, s.Modes)
	}
	if len(s.Compounds)+len(s.Links) > 0 {
		seed = append(seed, s.Compounds, s.Links)
	}
	raw, err := json.Marshal(seed)
	if err != nil || len(raw) > 256000 {
		return nil, fmt.Errorf("画板内容过大或格式有误")
	}
	sum := sha256.Sum256(raw)
	return map[string]any{"pageId": s.PageID, "document": s.Document, "layers": layers, "focus": s.Focus, "select": s.Select, "modes": s.Modes, "compounds": s.Compounds, "links": s.Links, "key": fmt.Sprintf("%x", sum[:12])}, nil
}
