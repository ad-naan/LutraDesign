const root=await figma.getNodeByIdAsync(input.target.nodeId);
if(!root || !("visible" in root)) throw Error("请选择画板或图层");
let page=root;
while(page&&page.type!=="PAGE")page=page.parent;
if(!page)throw Error("无法定位画板页面");
if(figma.currentPage.id!==page.id)await figma.setCurrentPageAsync(page);
const items=[],issues=[];
let count=0,done=true;
function hex(c){return "#"+[c.r,c.g,c.b].map(x=>Math.round(x*255).toString(16).padStart(2,"0")).join("").toUpperCase();}
function visit(n){
  if(items.length>=input.limit){done=false;return;}
  const i=count++;
  if (i>=input.offset) {
    const entry={id:n.id,parentId:n.parent.id,name:n.name,type:n.type,visible:n.visible,locked:n.locked,
      x:n.x,y:n.y,width:n.width,height:n.height};
    const flag=reason=>issues.push({id:n.id,reason});
    entry.revision=nodeRevision(n);
    if(n.isMask)entry.mask=n.maskType;
    if(n.blendMode)entry.blendMode=n.blendMode;
    if(n.pointCount)entry.points=n.pointCount;
    if(n.dashPattern&&n.dashPattern.length)entry.dashes=n.dashPattern;
    if(n.type==="TEXT"&&n.getStyledTextSegments){
      const segments=n.getStyledTextSegments(["fontName","fontSize","textDecoration","fills"]);
      if(segments.length>1)entry.runs=segments.slice(0,100).map(r=>({start:r.start,end:r.end,font:r.fontName,size:r.fontSize,decoration:r.textDecoration,fill:r.fills[0]&&r.fills[0].type==="SOLID"?hex(r.fills[0].color):null}));
    }
    for(const [field,kind,setter,attr] of styleFields)if(typeof n[attr]==="string"&&n[attr])entry[field]=n[attr];
    if(n.explicitVariableModes&&Object.keys(n.explicitVariableModes).length)entry.modes=n.explicitVariableModes;
    if(n.type==="BOOLEAN_OPERATION")entry.operation=n.booleanOperation;
    if(n.type==="VECTOR"&&n.vectorPaths&&JSON.stringify(n.vectorPaths).length<360)entry.paths=n.vectorPaths;
    if(/^(Frame|Group|Rectangle|Text|Ellipse) [0-9]+$/.test(n.name))flag("default_name");
    if(n.width<1||n.height<1)flag("small_or_empty");
    if("layoutMode" in n && n.layoutMode!=="NONE"){
      entry.layout={mode:n.layoutMode,gap:n.itemSpacing,padding:[n.paddingTop,n.paddingRight,n.paddingBottom,n.paddingLeft]};
    }
    if(Array.isArray(n.fills)){
      entry.fills=n.fills.map(f=>f.type==="SOLID"?hex(f.color):f.type);
      if(n.fills.some(f=>f.type==="IMAGE"))entry.imageModes=n.fills.filter(f=>f.type==="IMAGE").map(f=>f.scaleMode);
      if(input.palette.length && entry.fills.some(v=>v.startsWith("#")&&!input.palette.includes(v)))flag("off_palette");
    }
    if(n.type==="TEXT"){
      entry.text=n.characters;
      if(n.hasMissingFont)flag("missing_font");
      if(n.fontName===figma.mixed)flag("mixed_font");
      else {
        entry.font=n.fontName;
        if(input.fonts.length&&!input.fonts.includes(n.fontName.family))flag("off_font");
      }
      if(n.fontSize!==figma.mixed){
        entry.fontSize=n.fontSize;
        if(n.fontSize<input.minFontSize)flag("small_text");
      }
      if(!n.characters.trim())flag("empty_text");
      if(n!==root)issues.push(...checkLayout([n],root));
    }
    if("reactions" in n)entry.actions=n.reactions.length;
    if(entry.actions)entry.transitions=n.reactions.slice(0,10).map(r=>({trigger:r.trigger&&r.trigger.type,delayMs:r.trigger&&Math.round(1000*(r.trigger.timeout||r.trigger.delay||0)),targets:(r.actions||[]).map(a=>a.type==="NODE"?{id:a.destinationId,navigation:a.navigation,transition:a.transition}:{navigation:a.type})}));
    if(Array.isArray(n.fills)&&n.fills.length===1&&n.fills[0].boundVariables&&n.fills[0].boundVariables.color)entry.colorVariable=n.fills[0].boundVariables.color.id;
    if(n.rotation)entry.rotation=n.rotation;
    if(Array.isArray(n.effects)&&n.effects.length)entry.effects=n.effects.map(e=>e.type);
    if(n.constraints&&(n.constraints.horizontal!=="MIN"||n.constraints.vertical!=="MIN"))entry.constraints=n.constraints;
    if(n.type==="INSTANCE"||n.type==="COMPONENT")entry.variants=n.variantProperties||{};
    if("exportSettings" in n&&n.exportSettings.length)entry.exports=n.exportSettings.map(s=>s.format);
    if(n.boundVariables)entry.bindings=Object.keys(n.boundVariables);
    items.push(entry);
  }
  if("children" in n)for(const child of n.children){visit(child);if(!done)break;}
}
visit(root);
const result={pageId:page.id,name:root.name,rootId:root.id,items,issues,nextOffset:done?null:count};
if(JSON.stringify(result).length>14000)throw Error("请减小每页图层数量，长文本需要单独读取");
return result;
