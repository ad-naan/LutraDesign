# Windows accessibility adapter for LutraDesign. Only inspect Figma's active document window.
$ErrorActionPreference='Stop'
try{[Console]::OutputEncoding=[Text.UTF8Encoding]::new($false)}catch{}
$stage='uia'
trap { [Console]::Out.WriteLine('blocked|'+$stage+'|'+$_.InvocationInfo.ScriptLineNumber+'|'+$_.Exception.GetType().Name);exit 0 }
Add-Type -AssemblyName UIAutomationClient,UIAutomationTypes
$AE=[System.Windows.Automation.AutomationElement]
$Scope=[System.Windows.Automation.TreeScope]
$Ctl=[System.Windows.Automation.ControlType]
function Find-Controls($root,$property,$value){
 $filter=[System.Windows.Automation.PropertyCondition]::new($property,$value)
 $root.FindAll($Scope::Descendants,$filter)
}
$stage='process'
$windows=@(Get-Process -Name Figma -ErrorAction SilentlyContinue|Where-Object {$_.MainWindowHandle -ne 0 -and $_.SessionId -eq [Diagnostics.Process]::GetCurrentProcess().SessionId -and [IO.Path]::GetFileName($_.Path) -eq 'Figma.exe'})
if($windows.Count -ne 1){'no_window';return}
$proc=$windows[0]
$stage='window'
$root=$AE::FromHandle($proc.MainWindowHandle)
$caption=$root.Current.Name
if($caption -notmatch '^(.+) [-–] Figma$'){'no_window';return}
$doc=$Matches[1]
if($env:WD_LOCAL_TARGET -and $doc -cne $env:WD_LOCAL_TARGET){'mismatch';return}
function Verify-Window{
 if($root.Current.Name -cne $caption -or !$root.Current.IsEnabled){throw 'window changed'}
}
if(!$root.Current.IsEnabled){'dialog';return}
$phase=$env:WD_LOCAL_PHASE
$stage='restore'
$windowPattern=$root.GetCurrentPattern([System.Windows.Automation.WindowPattern]::Pattern)
if($windowPattern.Current.WindowVisualState -eq 'Minimized'){
 Verify-Window
 $windowPattern.SetWindowVisualState([System.Windows.Automation.WindowVisualState]::Normal)
 Start-Sleep -Milliseconds 1100
 $root=$AE::FromHandle($proc.MainWindowHandle)
 Verify-Window
}

function Locate-Control($container,$kind,[string[]]$names){
 $valid=@(Find-Controls $container $AE::ControlTypeProperty $kind|Where-Object {$_.Current.IsEnabled -and !$_.Current.IsOffscreen -and $_.Current.Name.Trim() -in $names})
 if($valid.Count -eq 1){return $valid[0]}
}
function Expand-Entry($element){
 if(!$element){throw 'menu missing'}
 $pattern=$element.GetCurrentPattern([System.Windows.Automation.ExpandCollapsePattern]::Pattern)
 if($pattern.Current.ExpandCollapseState -ne 'Expanded'){$pattern.Expand()}
 Start-Sleep -Milliseconds 320
}
$stage='panel'
$main=Locate-Control $root $Ctl::Button @('Main menu','主菜单','主選單')
function Manifest-Dialog{
 foreach($win in (Find-Controls $root $AE::ControlTypeProperty $Ctl::Window)){
  if($win.Current.ClassName -eq '#32770' -and $win.Current.Name -eq 'Pick extension manifest file' -and $win.Current.ProcessId -eq $proc.Id){return $win}
 }
}

if(!$main){'no_menu';return}
$panel=Locate-Control $root $Ctl::Window @('LutraDesign Local')
if($panel){'running|'+$doc;return}
$developmentNames=@('Development','开发','開發')
$plugins=@('Plugins','插件','外掛程式')
function Ensure-Child($parentNames,$childType,$childNames){
 for($i=0;$i -lt 12;$i++){
  Verify-Window
  $child=Locate-Control $root $childType $childNames
  if($child){return $child}
  if($i -eq 0 -or $i -eq 6){
   $parent=if($parentNames){Locate-Control $root $Ctl::MenuItem $parentNames}else{$main}
   if($parent){
    try{Expand-Entry $parent}catch{Start-Sleep -Milliseconds 200}
   }
  }
  Start-Sleep -Milliseconds 120
 }
}
$expanded=$false
try{
 $stage='menu'
 Verify-Window
 $expanded=$true
 for($attempt=0;$attempt -lt 2;$attempt++){
  $dev=Locate-Control $root $Ctl::Menu $developmentNames
  if($dev){break}
  if(!(Ensure-Child $null $Ctl::MenuItem $plugins)){continue}
  if(!(Ensure-Child $plugins $Ctl::MenuItem $developmentNames)){continue}
  $dev=Ensure-Child $developmentNames $Ctl::Menu $developmentNames
  if($dev){break}
 }
 if(!$dev){'no_menu';return}
 $stage='entry'
 $local=@(Find-Controls $dev $AE::NameProperty 'LutraDesign Local'|Where-Object {$_.Current.ControlType -in @($Ctl::MenuItem,$Ctl::CheckBox) -and !$_.Current.IsOffscreen})
 Verify-Window
 if($local.Count -eq 1){
  $stage='launch'
  $entry=$local[0]
  if(!$entry.Current.IsEnabled){'dialog';return}
  if($entry.Current.ControlType -eq $Ctl::CheckBox){
   $toggle=$entry.GetCurrentPattern([System.Windows.Automation.TogglePattern]::Pattern)
   if($toggle.Current.ToggleState -eq 'On'){'running|'+$doc;return}
   $toggle.Toggle()
  }else{
   $entry.GetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern).Invoke()
  }
  $expanded=$false
  'started|'+$doc;return
 }
 if($local.Count -gt 1 -or $phase -ne 'connect'){'import';return}
 $stage='picker'
 $importer=Locate-Control $dev $Ctl::MenuItem @('Import plugin from manifest…','Import plugin from manifest...','从清单导入插件…','从清单导入插件...','從資訊清單匯入外掛程式…')
 if(!$importer){'no_menu';return}
 Verify-Window
 $importer.GetCurrentPattern([System.Windows.Automation.InvokePattern]::Pattern).Invoke()
 $expanded=$false
 for($i=0;$i -lt 24;$i++){
  Start-Sleep -Milliseconds 180
  $win=Manifest-Dialog
  if($win -and $win.Current.NativeWindowHandle -gt 0){
   'picker '+$win.Current.NativeWindowHandle+' '+$proc.Id+'|'+$doc;return
  }
 }
 'import'
}finally{
 if($expanded -and $root.Current.Name -ceq $caption){
  try{$main.GetCurrentPattern([System.Windows.Automation.ExpandCollapsePattern]::Pattern).Collapse()}catch{}
 }
}
