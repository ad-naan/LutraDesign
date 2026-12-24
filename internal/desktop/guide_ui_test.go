package desktop

import (
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"
)

// Run the exact script emitted by html/template against a minimal mock DOM.
// No browser launch, user clipboard or Figma access in CI.
func TestGuideRenderedScript(t *testing.T) {
	node, e := exec.LookPath("node")
	if e != nil {
		t.Skip("node unavailable")
	}
	for _, mac := range []bool{false, true} {
		var g guide
		token := strings.Repeat("e", 48)
		h, e := g.handler("127.0.0.1:3857", token, "0.12.0", "设计 / manifest.json", mac)
		if e != nil {
			t.Fatal(e)
		}
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "http://127.0.0.1:3857/"+token+"/", nil)
		h.ServeHTTP(w, r)
		_, script, ok := strings.Cut(w.Body.String(), "<script nonce=\""+token+"\">")
		if !ok {
			t.Fatal("script missing or nonce mismatch")
		}
		script, _, ok = strings.Cut(script, "</script>")
		if !ok {
			t.Fatal("script incomplete")
		}
		const harness = `
const vm=require("node:vm"),assert=require("node:assert/strict");
const els={},queue=[],states=['connecting','waiting','outdated','ready'];
const element=id=>els[id]??={select(){this.selected=true},after(){}};
element('path').value='设计 / manifest.json';
element('prompt').textContent='设计一张海报';
let copied;
const c={document:{getElementById:element,body:{classList:{add(){}}}},navigator:{clipboard:{async writeText(t){copied=t}}},
setTimeout:fn=>queue.push(fn),fetch:async url=>{assert.equal(url,'./state');return {ok:true,json:async()=>({state:states.shift()})}}};
(async()=>{
 await vm.runInNewContext(require('node:fs').readFileSync(0,'utf8'),c);
 await element('copy').onclick();
 assert.equal(copied,'设计 / manifest.json');
 c.navigator.clipboard.writeText=async()=>{throw Error()};
 await element('copy').onclick();assert.equal(element('path').selected,true);
 await queue.shift()();assert.match(element('label').textContent,/等待插件/);
 await queue.shift()();assert.equal(element('first').hidden,true);
 await queue.shift()();assert.equal(element('success').hidden,false);
 assert.equal(element('setup').hidden,true);
 assert.equal(queue.length,0);
})().catch(e=>{console.error(e);process.exitCode=1})
`
		cmd := exec.Command(node, "-e", harness)
		cmd.Stdin = strings.NewReader(script)
		if data, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v", data, err)
		}
	}
}
