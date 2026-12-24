async function pages(input){
 const page=checkPage(input);
 if(input.action==="switch"){
  const dest=figma.root.children.find(p=>p.id===input.destinationId);
  if(!dest)throw Error("目标页面已改变");
  if(dest.id!==page.id)await figma.setCurrentPageAsync(dest);
  if(figma.currentPage.id!==dest.id)throw Error("页面切换未完成，请重新核对");
  return {status:"active",id:dest.id,name:dest.name};
 }
 if(input.action==="rename"&&page.name!==input.previousName)throw Error("原页面名称已改变");
 const existing=figma.root.children.filter(p=>p.name===input.name);
 if(existing.length)return {status:"review_existing",ids:existing.map(p=>p.id)};
 const dest=input.action==="create"?figma.createPage():page;
 try{dest.name=input.name}catch(e){if(dest!==page)dest.remove();throw e}
 return {status:dest===page?"updated":"created",id:dest.id,name:dest.name};
}
async function scopedNode(input){
 const n=await figma.getNodeByIdAsync(input.target.nodeId);
 if(!n||n.removed||!inScope(n.id)||n.name!==input.name||figma.currentPage.id!==input.pageId)throw Error("选区或页面已改变");
 let p=n;
 while(p&&p.type!=="PAGE"){
  if(p.locked||p.type==="INSTANCE")throw Error("图层已锁定或在实例内");
  p=p.parent;
 }
 if(!p||p.id!==input.pageId)throw Error("图层不在当前页面");
 return n;
}
async function review(input){
 const n=await scopedNode(input),key="wd_notes_v1";
 const notes=JSON.parse(n.getPluginData(key)||"[]");
 if(!Array.isArray(notes))throw Error("无法读取批注");
 const found=notes.find(v=>v.id===input.id);
 if(input.action==="list")return {status:"read",items:notes};
 if(input.action==="add"){
  if(found){
   if(found.message!==input.message)throw Error("编号已用于另一条批注");
   return {status:"review_existing",item:found};
  }
  if(notes.length>=40)throw Error("单个图层最多保留 40 条批注");
  notes.push({id:input.id,message:input.message,resolved:false});
 }else{
  if(!found)throw Error("未找到批注");
  found.resolved=input.action==="resolve";
 }
 const value=JSON.stringify(notes);
 n.setPluginData(key,value);
 if(n.getPluginData(key)!==value)throw Error("批注未通过回读检查");
 return {status:"updated",item:found||notes[notes.length-1]};
}
async function prototype(input){
 const root=await scopedNode(input);
 if(root.type!=="FRAME"||root.parent.id!==checkPage(input).id)throw Error("请选择页面顶层画板");
 const n=root.id===input.nodeId?root:root.findOne(child=>child.id===input.nodeId);
 if(!n||typeof n.setReactionsAsync!=="function"||nodeRevision(n)!==input.revision)throw Error("图层或版本已改变，请重新检查");
 for(let p=n;p&&p.id!==root.id;p=p.parent)if(p.locked||["COMPONENT","COMPONENT_SET","INSTANCE"].includes(p.type))throw Error("不能修改锁定图层、组件或实例");
 await routeScene(input,new Map([["source",n]]));
 return {status:"updated",revision:nodeRevision(n),id:n.id,count:n.reactions.length};
}
