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
const els={},queue=[],states=['connecting','waiting','outdated','ready','unavailable'];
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
 await queue.shift()();assert.equal(element('label').textContent,'待连接');
 assert.equal(element('title').textContent,'连接 Figma');
 assert.equal(element('service').textContent,'运行中');
 assert.equal(element('action').textContent,'打开插件目录');
 await queue.shift()();assert.equal(element('first').hidden,true);
 await queue.shift()();assert.equal(element('success').hidden,false);
 assert.equal(element('setup').hidden,true);
 await queue.shift()();assert.equal(element('success').hidden,true);
 assert.equal(element('service').textContent,'未启动');
 const calls=[];c.window={wails:{Window:{Minimise:()=>calls.push(1),ToggleMaximise:()=>calls.push(2),Close:()=>calls.push(3)}}};
 for(const id of ['min','max','exit'])element(id).onclick();
 assert.deepEqual(calls,[1,2,3]);
})().catch(e=>{console.error(e);process.exitCode=1})
`
		cmd := exec.Command(node, "-e", harness)
		cmd.Stdin = strings.NewReader(script)
		if data, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v", data, err)
		}
	}
}
