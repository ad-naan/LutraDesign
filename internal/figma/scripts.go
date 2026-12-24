// Package figma bundles static handlers into the plugin. Jobs carry data only.
package figma

import (
	_ "embed"
	"encoding/json"
	"strconv"
	"strings"
	"lutradesign/internal/bridge"
	"lutradesign/internal/design"
)

//go:embed inspect.js
var inspect string

//go:embed apply.js
var apply string

//go:embed typography.js
var typography string

//go:embed layout.js
var layout string

//go:embed advanced.js
var advanced string

//go:embed styles.js
var styles string

//go:embed bindings.js
var bindings string

//go:embed edit.js
var edit string

//go:embed assets.js
var assets string

//go:embed components.js
var components string

//go:embed tokens.js
var tokens string

//go:embed interactions.js
var interactions string

//go:embed appearance.js
var appearance string

//go:embed controller.js
var controller string

//go:embed create.js
var create string

//go:embed manifest.json
var manifest string

//go:embed ui.html
var ui string

//go:embed crypto.bundle.js
var cryptoBundle string

//go:embed template.js
var template string

var Version = "0.16.1"

func Files(secret string) map[string][]byte {
	code := layout + "\n" + assets + "\n" + appearance + "\n" + advanced + "\n" + bindings + "\n" + workspace + "\n" + typography + "\n" + template + "\n"
	copyHandler := structure + "\n" + edit + "\n" + copies
	for _, f := range []struct{ name, body string }{
		{"inspect", inspect}, {"localize", apply},
		{"audit", audit}, {"library", library}, {"copies", copyHandler},
		{"create", create}, {"components", interactions + "\n" + components},
		{"tokens", tokens}, {"styles", styles},
	} {
		code += "async function " + f.name + "(input){\n" + f.body + "\n}\n"
	}
	ports, _ := json.Marshal(bridge.Ports())
	domains := []string{}
	for _, port := range bridge.Ports() {
		domains = append(domains, "http://localhost:"+strconv.Itoa(port))
	}
	allowed, _ := json.Marshal(domains)
	config := strings.Replace(manifest, `["__LOCAL_DOMAINS__"]`, string(allowed), 1)
	html := strings.NewReplacer("__WD_VERSION__", Version, "__PAIR__", secret, "__PORTS__", string(ports), "/*__CRYPTO__*/", cryptoBundle).Replace(ui)
	return map[string][]byte{"manifest.json": []byte(config), "ui.html": []byte(html), "code.js": []byte(code + strings.Replace(controller, "__WD_VERSION__", Version, 1))}
}

type Request struct {
	Session string
	Data    any
}

func Create(scene design.Scene) (Request, error) {
	plan, err := design.PlanScene(scene)
	return Request{scene.FileKey, plan}, err
}

func Inspect(raw string) (Request, error) {
	t, e := design.ParseTarget(raw)
	return Request{t.FileKey, t}, e
}
func Apply(j design.Job) (Request, error) {
	p, e := design.Prepare(j)
	return Request{p.Target.FileKey, p}, e
}
