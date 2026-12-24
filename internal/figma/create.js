// Build only new nodes on the page observed by selection. Never reparent existing content.
function activePage(){
 const page=figma.currentPage;
 if(figma.root.name!==input.document||page.id!==input.pageId)throw Error("文件或页面已改变，请重新读取当前页面。");
 return page;
}
const marker="wd_scene_v1";
function previous(page){
 const ids=page.children.filter(n=>n.type==="FRAME"&&n.getPluginData(marker)===input.key).map(n=>n.id);
 return ids.length?{createdNodeIds:[],results:[{status:"review_existing",ids}]}:null;
}
const prior=previous(activePage());
if(prior)return prior;
const bindings=await prepareBindings(input);
const fonts=new Map(),masters=new Map();
const colors=new Map(),fontFallbacks=[];
let resolveFont;
for(const l of input.layers){
 if(l.kind!=="TEXT"||l.family)continue;
 if(l.textStyleId){
  const styled=bindings.styles.get(l.textStyleId).fontName;
  l.family=styled.family;l.style=styled.style;
  continue;
 }
 if(!resolveFont)resolveFont=await teamResolver();
 const match=await resolveFont(l.text,l.locale,l.style);
 if(match){
  if(match.fallback)fontFallbacks.push({key:l.key,font:match.font});
  l.family=match.font.family;l.style=match.font.style;
 }else{
  l.family="Inter";
  fontFallbacks.push({key:l.key,font:{family:l.family,style:l.style}});
 }
}
for(const l of input.layers){
 if(l.colorVariable&&!colors.has(l.colorVariable)){
  const v=await figma.variables.getVariableByIdAsync(l.colorVariable);
  if(!v||v.remote||v.resolvedType!=="COLOR")throw Error("请指定本文件的颜色变量。");
  colors.set(l.colorVariable,v);
 }
 if(l.kind==="INSTANCE"&&!masters.has(l.componentId)){
  const master=await figma.getNodeByIdAsync(l.componentId);
  if(!master||master.type!=="COMPONENT"||master.remote)throw Error("请选择文件内的具体组件或变体。");
  masters.set(l.componentId,master);
 }
 if(l.imageRef)imagePaint(l.imageRef,l.fit);
 if(l.kind==="TEXT")fonts.set(JSON.stringify([l.family,l.style]),{family:l.family,style:l.style});
 for(const r of l.runs||[])if(r.family||r.style){
  const f={family:r.family||l.family,style:r.style||l.style};
  fonts.set(JSON.stringify([f.family,f.style]),f);
 }
}
for(const font of fonts.values()){
 try{await figma.loadFontAsync(font)}
 catch(e){throw Error("未能加载字体 "+font.family+" "+font.style+"，请先查看可用字体。")}
}
const page=activePage();
const repeated=previous(page);
if(repeated)return repeated;

function rgb(s){
 return {r:parseInt(s.slice(1,3),16)/255,g:parseInt(s.slice(3,5),16)/255,b:parseInt(s.slice(5,7),16)/255};
}
function paints(color,end){
 if(!color)return [];
 if(!end)return [{type:"SOLID",color:rgb(color)}];
 return [{type:"GRADIENT_LINEAR",gradientTransform:[[0,1,0],[-1,0,1]],
  gradientStops:[color,end].map((s,position)=>({position,color:Object.assign({a:1},rgb(s))}))}];
}
function decorate(n,l){
 if(l.kind==="VECTOR")n.vectorPaths=[{windingRule:l.windingRule||"NONZERO",data:l.path}];
 if(l.points)n.pointCount=l.points;
 if(l.kind==="INSTANCE"){
  if(l.variants)switchVariant(n,l.variants);
  n.name=l.name;
  if(l.width)n.resize(l.width,l.height);
  if(l.opacity!==undefined)n.opacity=l.opacity;
  return;
 }
 if(l.kind==="TEXT"){
  n.fontName={family:l.family,style:l.style};
  n.fontSize=l.size;
  if(l.tracking)n.letterSpacing={unit:"PIXELS",value:l.tracking};
  if(l.lineHeight)n.lineHeight={unit:"PIXELS",value:l.lineHeight};
  n.characters=l.text;
  n.textAlignHorizontal=l.align||"LEFT";
  n.textAutoResize="HEIGHT";
  n.resize(l.width,Math.max(n.height,1));
 }else n.resize(l.width,l.height);
 n.name=l.name;
 n.fills=l.imageRef?[imagePaint(l.imageRef,l.fit)]:paints(l.fill,l.fillEnd);
 if(l.gradient)n.fills=[{type:"GRADIENT_"+l.gradient.type,gradientTransform:[[1,0,0],[0,1,0]],
  gradientStops:l.gradient.stops.map(s=>({position:s.position,color:Object.assign({a:s.alpha===undefined?1:s.alpha},rgb(s.color))}))}];
 for(const r of l.runs||[]){
  if(r.family||r.style)n.setRangeFontName(r.start,r.end,{family:r.family||l.family,style:r.style||l.style});
  if(r.size)n.setRangeFontSize(r.start,r.end,r.size);
  if(r.fill)n.setRangeFills(r.start,r.end,paints(r.fill));
  if(r.decoration)n.setRangeTextDecoration(r.start,r.end,r.decoration);
 }
 if(l.colorVariable)n.fills=[figma.variables.setBoundVariableForPaint(n.fills[0],"color",colors.get(l.colorVariable))];
 n.strokes=paints(l.stroke);
 if(l.stroke)n.strokeWeight=l.strokeWidth||1;
 if(l.dashes)n.dashPattern=l.dashes;
 if(l.radius)n.cornerRadius=l.radius;
 if(l.opacity!==undefined)n.opacity=l.opacity;
 if(l.kind==="FRAME"){
  n.clipsContent=!!l.clip;
  if(l.layout){
   n.layoutMode=l.layout;
   n.primaryAxisSizingMode="FIXED";
   n.counterAxisSizingMode="FIXED";
   n.resize(l.width,l.height);
   n.primaryAxisAlignItems=l.main||"MIN";
   n.counterAxisAlignItems=l.cross||"MIN";
   n.itemSpacing=l.gap||0;
   const p=l.padding||[0,0,0,0];
   n.paddingTop=p[0];n.paddingRight=p[1];n.paddingBottom=p[2];n.paddingLeft=p[3];
  }
 }
}
const make={
 STAR:()=>figma.createStar(),POLYGON:()=>figma.createPolygon(),
 VECTOR:()=>figma.createVector(),
 FRAME:()=>figma.createFrame(),TEXT:()=>figma.createText(),
 RECTANGLE:()=>figma.createRectangle(),ELLIPSE:()=>figma.createEllipse()
};
const made=[],keys=new Map(),texts=[];
let x=0,y=0;
if(page.children.length){
 x=page.children.reduce((edge,n)=>Math.max(edge,n.x+n.width),0)+120;
 y=page.children[0].y;
}
let root;
const restore=keepSelection(page);
let selectionHandled=false;
try{
 for(const l of input.layers){
  const n=l.kind==="INSTANCE"?masters.get(l.componentId).createInstance():make[l.kind]();
  made.push(n);
  decorate(n,l);
  if(!l.parent){
   root=n;
   root.x=x;root.y=y;
  }else{
   const parent=keys.get(l.parent);
   parent.appendChild(n);
   if(parent.layoutMode==="NONE"){n.x=l.x||0;n.y=l.y||0}
  }
  keys.set(l.key,n);
  applyAppearance(n,l,l.parent?keys.get(l.parent):null);
  if(l.mask){n.isMask=true;n.maskType=l.mask}
  if(l.blendMode)n.blendMode=l.blendMode;
  if(l.kind==="TEXT")texts.push(n);
 }
 if(bindings.styles.size||bindings.numbers.size||bindings.modes.length){
  restore();selectionHandled=true;
  await bindScene(input,keys,bindings);
  activePage();
 }
 compose(input,keys,made,rgb);
 if(input.links&&input.links.length){
  if(!selectionHandled)restore();
  selectionHandled=true;
  await routeScene(input,keys);
  activePage();
 }
 const problems=checkLayout(texts,root);
 const item={id:root.id,status:"created",name:root.name,width:root.width,height:root.height,
  fontFallbacks,layerCount:made.filter(n=>!n.removed).length,warningCount:problems.length,warnings:problems.slice(0,12),
  layers:Array.from(keys.keys()).filter(k=>!keys.get(k).removed).map(k=>({key:k,id:keys.get(k).id}))};
 root.setPluginData(marker,input.key);
 if(input.focus){
  try{figma.viewport.scrollAndZoomIntoView([root])}catch(e){item.focusFailed=true}
 }
 if(input.select){page.selection=[root];selectionHandled=true}
 return {createdNodeIds:[root.id],results:[item]};
}catch(err){
 const leftovers=[];
 for(let i=made.length-1;i>=0;i--){
  const n=made[i];
  if(!n.removed){try{n.remove()}catch(e){leftovers.push(n.id)}}
 }
 throw Error("创建中止，已尝试清理本次生成的图层。"+String(err)+(leftovers.length?" 请核对 "+leftovers.join(","):""));
}finally{if(!selectionHandled)restore()}
