const page=figma.currentPage;
function current(){
 const root=page.children.find(n=>n.id===input.target.nodeId);
 if(figma.currentPage.id!==input.pageId||page.id!==input.pageId||!root||root.name!==input.name||!inScope(root.id))throw Error("原稿或选区已改变");
 return root;
}
current();
const spec={
 PAINT:["getLocalPaintStylesAsync","createPaintStyle","fills","paints"],
 EFFECT:["getLocalEffectStylesAsync","createEffectStyle","effects","effects"],
 GRID:["getLocalGridStylesAsync","createGridStyle","layoutGrids","layoutGrids"],
 TEXT:["getLocalTextStylesAsync","createTextStyle"]
};
const existing=new Map();
for(const item of input.items)if(!existing.has(item.kind)){
 const styles=await figma[spec[item.kind][0]]();
 existing.set(item.kind,styles);
}
const root=current();
const nodes=new Map();
function visit(n){
 if(nodes.size>=3000)throw Error("画板过大，请分批提取样式");
 nodes.set(n.id,n);
 if("children" in n)for(const c of n.children)visit(c);
}
visit(root);
const createdStyles=[],results=[];
try{
 for(const item of input.items){
  const n=nodes.get(item.id);
  if(!n)throw Error("样式来源不在目标内");
  const prior=existing.get(item.kind).filter(s=>s.name===item.name);
  if(prior.length){results.push({name:item.name,kind:item.kind,status:"review_existing",ids:prior.map(s=>s.id)});continue}
  const meta=spec[item.kind];
  const style=figma[meta[1]]();
  createdStyles.push(style);
  style.name=item.name;
  if(item.kind==="TEXT"){
   if(n.type!=="TEXT"||n.hasMissingFont)throw Error("请选择无缺失字体的文字层");
   for(const key of ["fontName","fontSize","lineHeight","letterSpacing","textCase","textDecoration","paragraphIndent","paragraphSpacing"]){
    if(n[key]===figma.mixed)throw Error("请使用统一文字格式");
    style[key]=n[key];
   }
  }else{
   const values=n[meta[2]];
   if(!Array.isArray(values)||!values.length)throw Error("来源没有可用的 "+item.kind+" 属性");
   style[meta[3]]=values;
  }
  results.push({name:style.name,kind:item.kind,styleId:style.id,status:"created"});
 }
 if(createdStyles.length)figma.commitUndo();
 return {results};
}catch(err){
 const leftover=[];
 for(const s of createdStyles.reverse())try{s.remove()}catch(e){leftover.push(s.id)}
 throw Error(String(err)+(leftover.length?" 请核对样式 "+leftover.join(","):""));
}
