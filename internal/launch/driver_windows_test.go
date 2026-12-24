package launch

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"lutradesign/internal/setup"
)

const testDoc = "LutraDesign · 多语言画板联调"

func TestLocalControls(t *testing.T) {
	mode := os.Getenv("LUTRADESIGN_LOCAL_UIA")
	if mode != "picker" && mode != "restart" && mode != "start" && mode != "cold" {
		t.Skip("explicitly opt in on the test desktop")
	}
	p, e := setup.UserPaths()
	if e != nil {
		t.Fatal(e)
	}
	if e = p.VerifyLocalPlugin(); e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	original := adapter
	defer func() { adapter = original }()
	if mode == "picker" {
		// Simulate an unregistered entry in the menu, exercise the real chooser
		// and cancel after path verification to avoid a duplicate registration.
		adapter = strings.Replace(adapter, "if($panel){", "if($false){", 1)
		adapter = strings.Replace(adapter, "$local=@(Find-Controls $dev $AE::NameProperty 'LutraDesign Local'", "$local=@(Find-Controls $dev $AE::NameProperty 'LutraDesign Missing - test only'", 1)
		value, err := native(ctx, "connect", testDoc)
		var h uintptr
		var pid uint32
		s, doc, _ := strings.Cut(value, "|")
		if _, e := fmt.Sscanf(s, "picker %d %d", &h, &pid); e != nil || err != nil || doc != testDoc {
			t.Fatal("dialog unavailable", value, err)
		}
		time.Sleep(700 * time.Millisecond)
		if e := fillManifest(h, pid, filepath.Join(p.PluginDir(), "manifest.json"), false); e != nil {
			t.Fatal(e)
		}
		time.Sleep(500 * time.Millisecond)
		if dialogOK(h, pid) {
			t.Fatal("did not dismiss test picker")
		}
		t.Log("verified and cancelled personal manifest")
		return
	}
	if mode == "restart" || mode == "cold" {
		adapter = strings.Split(adapter, "if($panel){")[0] +
			`if(!$panel){'closed';return}
  $close=Locate-Control $panel $Ctl::Button @('Close','关闭')
  Verify-Window
  $close.GetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern).Invoke()
  for($i=0;$i -lt 20;$i++){
   Start-Sleep -Milliseconds 180
   if(!(Locate-Control $root $Ctl::Window @('LutraDesign Local'))){'closed';return}
  }`
		out, err := native(ctx, "closeTest", testDoc)
		if err != nil || out != "closed" {
			t.Fatal("close", out, err)
		}
		adapter = original
		t.Log("closed Local for cold-start test")
		if mode == "cold" {
			return
		}
	}
	result, e := Open(ctx, p, testDoc)
	t.Log(result)
	if e != nil {
		t.Fatal(e)
	}
	if mode == "restart" && result.Action != "started" {
		t.Fatal("expected fresh launch")
	}
}
