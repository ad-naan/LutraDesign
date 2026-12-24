on exactItem(containerMenu, labels)
 tell application "System Events"
  repeat with labelText in labels
   set entries to (menu items of containerMenu whose name is (contents of labelText))
   if (count of entries) is 1 then return item 1 of entries
  end repeat
 end tell
 return missing value
end exactItem

on developerMenu(proc)
 tell application "System Events"
  tell proc
   repeat with pluginName in {"Plugins", "插件", "外掛程式"}
    if exists menu bar item (contents of pluginName) of menu bar 1 then
     set branch to menu bar item (contents of pluginName) of menu bar 1
     click branch
     delay 0.2
     set dev to my exactItem(menu 1 of branch, {"Development", "开发", "開發"})
     if dev is missing value then return missing value
     click dev
     delay 0.25
     return menu 1 of dev
    end if
   end repeat
  end tell
 end tell
 return missing value
end developerMenu

on run argv
 set manifestPath to item 1 of argv
 set targetName to item 2 of argv
 try
  tell application "System Events"
   if not UI elements enabled then return "permission"
   set appList to (application processes whose bundle identifier is "com.figma.Desktop")
   if (count of appList) is not 1 then return "no_window"
   set proc to item 1 of appList
   tell proc
    if (count windows) is not 1 then return "no_window"
    set titleBefore to name of front window
    set docName to titleBefore
    if titleBefore ends with " - Figma" or titleBefore ends with " – Figma" then set docName to text 1 thru -9 of titleBefore
    if docName is in {"", "Figma", "Home", "Recents", "Drafts", "最近", "草稿"} then return "no_window"
    if targetName is not "" and targetName is not docName then return "mismatch"
    if exists sheet 1 of front window then return "dialog"
    set frontmost to true
    delay 0.25
    if not frontmost or name of front window is not titleBefore then return "mismatch"
    set dev to my developerMenu(proc)
    if dev is missing value then return "no_menu"
    set localItem to my exactItem(dev, {"LutraDesign Local"})
    set actionName to "started"
    if localItem is missing value then
     set importer to my exactItem(dev, {"Import plugin from manifest…", "Import plugin from manifest...", "从清单导入插件…", "從資訊清單匯入外掛程式…"})
     if importer is missing value then return "no_menu"
     if not frontmost or name of front window is not titleBefore then return "mismatch"
     click importer
     repeat 20 times
      if exists sheet 1 of front window then exit repeat
      delay 0.15
     end repeat
     if not frontmost or not (exists sheet 1 of front window) then return "import"
     set picker to sheet 1 of front window
     if not (exists button "Open" of picker) and not (exists button "打开" of picker) and not (exists button "開啟" of picker) then return "import"
     keystroke "g" using {command down, shift down}
     delay 0.45
     if not frontmost or not (exists sheet 1 of picker) then return "import"
     set pathSheet to sheet 1 of picker
     if not (exists text field 1 of pathSheet) then return "import"
     set value of text field 1 of pathSheet to manifestPath
     delay 0.4
     if not frontmost or (value of text field 1 of pathSheet) is not manifestPath then return "import"
     key code 36
     delay 0.7
     if not frontmost or (exists sheet 1 of picker) then return "import"
     if not (exists text field 1 of picker) then return "import"
     set chosen to value of text field 1 of picker
     if chosen is not "manifest.json" and chosen is not manifestPath then return "import"
     click (first button of picker whose subrole is "AXDefaultButton")
     delay 1.2
     if not frontmost or exists sheet 1 of front window then return "import"
     if name of front window is not titleBefore then return "mismatch"
     set dev to my developerMenu(proc)
     if dev is missing value then return "import"
     set localItem to my exactItem(dev, {"LutraDesign Local"})
     if localItem is missing value then return "import"
     set actionName to "imported"
    end if
    if not frontmost or name of front window is not titleBefore then return "mismatch"
    if exists attribute "AXMenuItemMarkChar" of localItem then
     set mark to value of attribute "AXMenuItemMarkChar" of localItem
     if mark is not missing value and mark is not "" then
      key code 53
      return "running|" & docName
     end if
    end if
    click localItem
    return actionName & "|" & docName
   end tell
  end tell
 on error messageText number errNumber
  if errNumber is -1743 or errNumber is -25211 or errNumber is -1719 then return "permission"
  return "no_menu"
 end try
end run
