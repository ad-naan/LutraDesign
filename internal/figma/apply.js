// Only clone a top-level frame. Never mutate an existing node on a retry.
const page = figma.root.children.find(n => n.id === input.pageId);
if (!page) throw Error("原页面已变更，请重新读取画板。");
if (page.id !== figma.currentPage.id) await figma.setCurrentPageAsync(page);
const source = page.children.find(n => n.id === input.target.nodeId);
if (!source || source.type !== "FRAME" || source.name !== input.name || source.locked)
  throw Error("画板已变更或锁定，已停止。");
const rows = new Map(input.rows.map(r => [r.id,r]));
function snapshot() {
  const nodes = source.findAllWithCriteria({types:["TEXT"]}).filter(n=>n.characters.trim());
  if (nodes.length !== rows.size) throw Error("原稿文字数量已变更，已停止。");
  return nodes.map(n=>{
    const row = rows.get(n.id);
    if (!row || n.characters !== row.text || n.hasMissingFont || n.fontName === figma.mixed ||
        (n.boundVariables||{}).characters || (n.componentPropertyReferences||{}).characters)
      throw Error("原文、绑定或字体已变更，请检查图层 " + n.id);
    for(let p=n; !p || p.id!==source.id; p=p.parent) {
      if (!p || p.locked || ["INSTANCE","COMPONENT","COMPONENT_SET"].includes(p.type))
        throw Error("存在锁定或组件文字，请检查图层 " + n.id);
    }
    return {row, font:n.fontName, styled:!!(n.textStyleId || (n.boundVariables||{}).fontFamily || (n.boundVariables||{}).fontStyle || (n.boundVariables||{}).fontWeight)};
  });
}
const before = snapshot();
const fonts = new Map(before.map(({font}) => [JSON.stringify(font),font]));
for (const font of fonts.values()) await figma.loadFontAsync(font);
const choices=await fontChoices(input,before);
if (source.removed || source.parent.id !== page.id || !inScope(source.id) || source.locked || source.name!==input.name ||
    JSON.stringify(snapshot()) !== JSON.stringify(before)) throw Error("加载字体时原稿发生变化，请重试。");
const createdNodeIds=[], mutatedNodeIds=[], results=[];
let x=page.children.reduce((v,n)=>Math.max(v,n.x+n.width),0)+120;
for (const {locale,key} of input.variants) {
  const suffix = " [WD-" + key + "]";
  const name = input.name + " / " + locale + suffix;
  const matches = page.children.filter(n=>n.name.endsWith(suffix));
  if (matches.length) {
    results.push({locale,status:"review_existing",ids:matches.map(n=>n.id)});
    continue;
  }
  let copy;
  try {
    copy=source.clone();
    copy.setPluginData("wd_scene_v1","");
    copy.name="待检查 " + name;
    copy.x=x; copy.y=source.y;
    const nodes=copy.findAllWithCriteria({types:["TEXT"]}).filter(n=>n.characters.trim());
    if(nodes.length!==before.length) throw Error("副本图层数量异常");
    const edited=[],fontChanges=[],fontFallbacks=[];
    for (let i=0;i<nodes.length;i++){
      const n=nodes[i], {row,font}=before[i];
      if(n.characters!==row.text || n.fontName.family!==font.family || n.fontName.style!==font.style)
        throw Error("副本结构与原稿不一致");
      const text=row.translations[locale];
      if(text!==row.text){
        const key=locale+"/"+row.id, choice=choices.get(key);
        if(choice && (font.family!==choice.font.family||font.style!==choice.font.style)){
          n.fontName=choice.font;
          fontChanges.push(n.id);
        }
        if(choices.has(key)&&(!choice||choice.fallback))fontFallbacks.push(n.id);
        n.characters=text;
        if (n.characters!==text) throw Error("副本文字写入不完整");
        edited.push(n.id);
      }
    }
    const warnings=checkLayout(nodes,copy);
    copy.name=name;
    x+=copy.width+120;
    createdNodeIds.push(copy.id);
    mutatedNodeIds.push(...edited);
    results.push({locale,status:"created",id:copy.id,width:copy.width,height:copy.height,
      fontChanges,fontFallbacks,warningCount:warnings.length,warnings:warnings.slice(0,10)});
  } catch(e) {
    // Only this new, unfinished copy may be removed.
    let leftover=null;
    if(copy && !copy.removed) {
      try {copy.remove();} catch(ignore) {leftover=copy.id;}
    }
    results.push({locale,status:"failed",reason:String(e),leftover});
    break;
  }
}
return {createdNodeIds,mutatedNodeIds,results};
