function restructure(root,ops,lookup){
 function node(id){
  const n=lookup(id);
  if(!n||n.removed)throw Error("操作依赖的图层已移除");
  let p=n;
  while(p&&p.id!==root.id){
   if(p.locked||["INSTANCE","COMPONENT","COMPONENT_SET"].includes(p.type))throw Error("受保护图层");
   p=p.parent;
  }
  if(!p)throw Error("操作超出副本范围");
  return n;
 }
 for(const op of ops){
  const nodes=op.ids.map(node),n=nodes[0],parent=n.parent;
  if(nodes.some(c=>c.id===root.id||c.parent.id!==parent.id))throw Error("只能处理同级子图层");
  if(op.action==="move"){
   const dest=node(op.parentId);
   if(dest.type!=="FRAME")throw Error("目标需要是容器");
   for(let p=dest;p;p=p.parent)if(p.id===n.id)throw Error("不能移动到自身内部");
   if(op.index===undefined)dest.appendChild(n);
   else dest.insertChild(op.index,n);
  }else if(op.action==="group"){
   const first=parent.children.findIndex(c=>nodes.some(x=>x.id===c.id));
   figma.group(nodes,parent,first).name=op.name;
  }else if(op.action==="ungroup"){
   if(n.type!=="GROUP")throw Error("仅可解散普通编组");
   figma.ungroup(n);
  }else if(op.action==="remove")n.remove();
  else if(op.action==="duplicate"){
   if("children" in n&&n.findAll().length>200)throw Error("复制内容过多，请拆分操作");
   const clone=n.clone();
   clone.name=op.name;
   if(clone.parent.id!==parent.id)parent.appendChild(clone);
  }else if(op.action==="lock")n.locked=true;
 }
}
