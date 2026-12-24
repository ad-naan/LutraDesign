// Resolve references on the already confirmed page. Never edit artwork here.
function template(input){
 const page=figma.currentPage;
 if(page.id!==input.pageId||figma.root.name!==input.document)
  throw Error("文件或页面已变化，请重新读取选区。");
 const selection=page.selection;
 if(!Array.isArray(input.selectionIds)||selection.length!==input.selectionIds.length||
    selection.some((n,i)=>n.id!==input.selectionIds[i]))
  throw Error("选区已变化，请重新核对当前目标。");
 const visible=n=>n.visible!==false&&!n.locked&&!n.removed;
 const frames=page.children.filter(n=>n.type==="FRAME"&&visible(n));
 const bounds=figma.viewport&&figma.viewport.bounds;
 function view(n){
  const b=n.absoluteBoundingBox;
  if(!bounds||!b||!b.width||!b.height)return {area:0,center:false};
  const x=bounds.x+bounds.width/2,y=bounds.y+bounds.height/2;
  const w=Math.max(0,Math.min(bounds.x+bounds.width,b.x+b.width)-Math.max(bounds.x,b.x));
  const h=Math.max(0,Math.min(bounds.y+bounds.height,b.y+b.height)-Math.max(bounds.y,b.y));
  return {area:w*h,center:x>=b.x&&x<=b.x+b.width&&y>=b.y&&y<=b.y+b.height};
 }
 let matches=[],reason="page";
 const name=(input.name||"").trim().toLowerCase();
 if(input.nodeId){
  reason="confirmed";
  matches=frames.filter(n=>n.id===input.nodeId&&(!name||n.name.trim().toLowerCase()===name));
 }else if(name){
  reason="name";
  matches=frames.filter(n=>n.name.trim().toLowerCase()===name);
  if(!matches.length)matches=frames.filter(n=>n.name.toLowerCase().includes(name));
 }else if(selection.length){
  reason="selection";
  const roots=new Set();
  for(let n of selection){
   while(n&&n.parent&&n.parent.id!==page.id)n=n.parent;
   if(!n||n.type!=="FRAME"||!visible(n))return {status:"unsupported",reason:"当前选区不在可用的独立画板内",candidates:[]};
   roots.add(n.id);
  }
  matches=frames.filter(n=>roots.has(n.id));
 }else{
  const seen=frames.map(n=>({n,v:view(n)})).filter(x=>x.v.area>0).sort((a,b)=>b.v.area-a.v.area);
  if(seen.length){
   reason="viewport";
   matches=seen.map(x=>x.n);
   // A single centered frame with only narrow slivers of adjacent art.
   if(seen.length>1&&seen[0].v.center&&seen[0].v.area>=bounds.width*bounds.height*0.5&&
      seen.slice(1).reduce((sum,x)=>sum+x.v.area,0)<seen[0].v.area*0.1)
     matches=[seen[0].n];
  }else matches=frames;
 }
 const describe=n=>({id:n.id,name:n.name.slice(0,240),width:n.width,height:n.height,x:n.x,y:n.y});
 const total=matches.length;
 if(total!==1||input.listOnly){
  const start=input.offset||0;
  return {status:total===0?"not_found":total===1?"matched":"ambiguous",reason,total,
   candidates:matches.slice(start,start+16).map(describe),nextOffset:start+16<total?start+16:null};
 }
 const picked=matches[0];
 if(selection.length!==1||selection[0].id!==picked.id)page.selection=[picked];
 if(page.selection.length!==1||page.selection[0].id!==picked.id)throw Error("未能确认目标画板，请重新核对当前页面。");
 return {status:"selected",reason,frame:describe(picked)};
}
