// Execute only against the supplied file. Path mapping is fixed before edits.
const page=figma.root.children.find(p=>p.id===input.pageId);
if (!page) throw Error("页面已变更");
if (figma.currentPage.id!==page.id) throw Error("页面已改变，请重新获取选区。");
const root=page.children.find(n=>n.id===input.target.nodeId);
if (!root || root.type!=="FRAME" || root.locked || root.name!==input.name) throw Error("画板已变更或锁定");
function index(root) {
  const nodes=[], path=new Map();
  function visit(n,protectedParent) {
    if(nodes.length>=3000) throw Error("画板较大，请拆分任务");
    const blocked=protectedParent || n.locked || ["INSTANCE","COMPONENT","COMPONENT_SET"].includes(n.type);
    path.set(n.id,{slot:nodes.length,blocked,switchable:!protectedParent&&!n.locked&&n.type==="INSTANCE"});
    nodes.push(n);
    if ("children" in n) for(const child of n.children) visit(child,blocked);
  }
  visit(root,false);
  return {nodes,path};
}
const source=index(root);
function original(id,variants) {
  const item=source.path.get(id);
  if(!item || (variants?!item.switchable:item.blocked)) throw Error("图层不在画板中、已锁定或属于组件 "+id);
  return source.nodes[item.slot];
}
function signature(nodes){
  return JSON.stringify(nodes.map(n=>[n.id,n.name,n.type,n.locked,n.width,n.height,n.type==="TEXT"?n.characters:null]));
}
const initial=signature(source.nodes);
const fonts=new Map();
for (const node of source.nodes) if(node.type==="TEXT" && node.characters.length) {
  if(node.hasMissingFont)throw Error("请检查缺失字体 "+node.id);
  for (const font of node.getRangeAllFontNames(0,node.characters.length)) fonts.set(JSON.stringify(font),font);
}
function assertPatch(n,e){
  if(e.path&&n.type!=="VECTOR"||e.rotation!==undefined&&(!("rotation" in n)||(n.boundVariables||{}).rotation))throw Error("请核对路径类型或旋转属性");
  if (e.text!==undefined || e.fontSize!==undefined) {
    if(n.type!=="TEXT" || !n.characters.length || n.fontName===figma.mixed || (n.componentPropertyReferences||{}).characters ||
      (n.boundVariables||{}).characters || e.original!==undefined && e.original!==n.characters)
      throw Error("文字已改变、受保护或含混合字体 "+e.id);
    if(e.fontSize!==undefined && n.textStyleId)throw Error("字号由文字样式管理 "+e.id);
  }
  if ((e.padding!==undefined||e.gap!==undefined)&&!["HORIZONTAL","VERTICAL"].includes(n.layoutMode))
    throw Error("请选择横向或纵向自动布局容器 "+e.id);
  if ((e.x!==undefined || e.y!==undefined) && n.parent.layoutMode && n.parent.layoutMode!=="NONE" && n.layoutPositioning!=="ABSOLUTE")
    throw Error("自动布局内不能直接定位 "+e.id);
  for(const [prop,sourceProp] of [["radius","cornerRadius"],["gap","itemSpacing"],["fontSize","fontSize"],["opacity","opacity"],["visible","visible"],["width","width"],["height","height"],["x","x"],["y","y"],["padding","paddingLeft"],["padding","paddingTop"],["padding","paddingRight"],["padding","paddingBottom"]]){
    if(e[prop]!==undefined && (!(sourceProp in n)||(n.boundVariables||{})[sourceProp])) throw Error("属性不可用或已绑定 "+e.id+" "+prop);
  }
  if(e.imageRef)imagePaint(e.imageRef,e.fit);
  for(const [prop,attr] of [["fill","fills"],["stroke","strokes"],["imageFrom","fills"],["imageRef","fills"]]){
    if(!e[prop])continue;
    const paints=n[attr];
    if(!Array.isArray(paints)||paints.length!==1||n[prop==="stroke"?"strokeStyleId":"fillStyleId"]||((n.boundVariables||{})[attr]||[]).length||(paints[0].boundVariables||{}).color||
       (prop==="imageRef"?n.type==="TEXT"||!["IMAGE","SOLID"].includes(paints[0].type):paints[0].type!==(prop==="imageFrom"?"IMAGE":"SOLID")))throw Error("仅支持未绑定样式的单色或单图填充 "+e.id);
  }
  if(e.imageFrom){
    const images=original(e.imageFrom).fills;
    if(!Array.isArray(images)||images.length!==1||images[0].type!=="IMAGE"||!images[0].imageHash)throw Error("请确认来源图层只有一张图片");
  }
}
function rgb(hex){return {r:parseInt(hex.slice(1,3),16)/255,g:parseInt(hex.slice(3,5),16)/255,b:parseInt(hex.slice(5,7),16)/255};}
function patch(n,e){
  if(e.path){
    const w=n.width,h=n.height;
    n.vectorPaths=[{windingRule:"NONZERO",data:e.path}];
    n.resize(w,h);
  }
  if(e.rotation!==undefined)n.rotation=e.rotation;
  if(e.variants){switchVariant(n,e.variants);return}
  if(e.text!==undefined)n.characters=e.text;
  if(e.name!==undefined)n.name=e.name;
  for(const attr of ["visible","opacity","fontSize","x","y"])if(e[attr]!==undefined)n[attr]=e[attr];
  if(e.width!==undefined||e.height!==undefined)n.resize(e.width||n.width,e.height||n.height);
  if(e.radius!==undefined)n.cornerRadius=e.radius;
  if(e.gap!==undefined)n.itemSpacing=e.gap;
  if(e.padding!==undefined)n.paddingLeft=n.paddingRight=n.paddingTop=n.paddingBottom=e.padding;
  if(e.fill)n.fills=[Object.assign({},n.fills[0],{color:rgb(e.fill)})];
  if(e.imageRef)n.fills=[imagePaint(e.imageRef,e.fit)];
  if(e.stroke)n.strokes=[Object.assign({},n.strokes[0],{color:rgb(e.stroke)})];
  if(e.imageFrom)n.fills=[Object.assign({},n.fills[0],{imageHash:original(e.imageFrom).fills[0].imageHash,scaleMode:e.fit||"FILL"})];
}
for (const f of fonts.values()) await figma.loadFontAsync(f);
if(root.removed || figma.currentPage.id!==page.id || root.parent.id!==page.id || !inScope(root.id) || initial!==signature(index(root).nodes))throw Error("原稿或选区已变更");
for(const out of input.outputs){
  if(out.mode==="scale"&&Math.abs(root.height*out.width/root.width-out.height)>0.01)throw Error("等比缩放要求宽高比一致");
  for (const e of out.edits||[])assertPatch(original(e.id,e.variants),e);
}
const results=[],createdNodeIds=[],mutatedNodeIds=[];
const restore=keepSelection(page);
try{
if(input.revisions)return editOriginal();
let x=page.children.reduce((a,n)=>Math.max(a,n.x+n.width),0)+120;
for(const out of input.outputs){
  const suffix=" [WD-"+out.key+"]";
  const prior=page.children.filter(n=>n.name.endsWith(suffix));
  if(prior.length){results.push({label:out.label,status:"review_existing",ids:prior.map(n=>n.id)});continue;}
  let c;
  try{
    c=root.clone();
    c.setPluginData("wd_scene_v1","");
    for(const node of index(c).nodes)if(node.getPluginData&&node.getPluginData("wd_notes_v1"))node.setPluginData("wd_notes_v1","");
    c.name="待检查 "+out.label+suffix;
    const all=index(c).nodes;
    if(all.length!==source.nodes.length)throw Error("副本结构不一致");
    if(out.width){
      if(out.mode==="scale")c.rescale(out.width/root.width);
      else c.resize(out.width,out.height);
    }
    const changed=[];
    for (const e of out.edits||[]){
      const n=all[source.path.get(e.id).slot], src=original(e.id,e.variants);
      if(n.type!==src.type || (n.type==="TEXT"&&n.characters!==src.characters))throw Error("副本结构已变化");
      patch(n,e);changed.push(n.id);
    }
    if(out.structure)restructure(c,out.structure,id=>{
      original(id);
      return all[source.path.get(id).slot];
    });
    c.x=x;c.y=root.y;
    if(out.width&&(Math.abs(c.width-out.width)>0.05||Math.abs(c.height-out.height)>0.05))throw Error("自动布局约束不允许指定尺寸");
    const problems=checkLayout(index(c).nodes.filter(n=>n.type==="TEXT" && n.characters),c);
    c.name=out.label+suffix;
    createdNodeIds.push(c.id);mutatedNodeIds.push(...changed);
    results.push({label:out.label,id:c.id,name:c.name,status:"created",width:c.width,height:c.height,warningCount:problems.length,warnings:problems.slice(0,6)});
    x+=c.width+120;
  } catch(err){
    let leftover=null;
    if(c&&!c.removed){try{c.remove();}catch(ignore){leftover=c.id;}}
    results.push({status:"failed",label:out.label,reason:String(err),leftover});break;
  }
}
return {results,createdNodeIds,mutatedNodeIds};
}finally{restore()}
