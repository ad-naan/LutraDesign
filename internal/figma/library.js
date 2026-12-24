// Read only one explicitly requested inventory at a time.
let records;
if(input.kind==="fonts"){
  records=(await figma.listAvailableFontsAsync()).map(f=>f.fontName);
} else if(input.kind==="collections"){
  records=(await figma.variables.getLocalVariableCollectionsAsync()).map(c=>({id:c.id,name:c.name,modes:c.modes,count:c.variableIds.length}));
} else if(input.kind==="variables"){
  const c=await figma.variables.getVariableCollectionByIdAsync(input.collectionId);
  if(!c || c.remote)throw Error("请指定当前文件中的变量集合");
  const pageIds=c.variableIds.slice(input.offset,input.offset+input.limit);
  const values=[];
  for(const id of pageIds){
    const v=await figma.variables.getVariableByIdAsync(id);
    if(!v)throw Error("变量发生变化，请重新读取");
    values.push({id,name:v.name,type:v.resolvedType,scopes:v.scopes,values:v.valuesByMode});
  }
  return checked(values,c.variableIds.length);
} else if(input.kind==="components"){
  const p=figma.root.children.find(p=>p.id===input.pageId);
  if(!p)throw Error("目标页面不存在");
  if(figma.currentPage.id!==p.id)await p.loadAsync();
  records=p.findAllWithCriteria({types:["COMPONENT","COMPONENT_SET"]}).map(n=>({id:n.id,name:n.name,type:n.type,key:n.key,parentId:n.parent.id,variants:n.type==="COMPONENT"?n.variantProperties||{}:undefined}));
} else if(input.kind==="pages"){
  records=figma.root.children.map(n=>({id:n.id,name:n.name}));
} else {
  const styles=input.kind==="text"?await figma.getLocalTextStylesAsync():
    input.kind==="paint"?await figma.getLocalPaintStylesAsync():
    input.kind==="grid"?await figma.getLocalGridStylesAsync():await figma.getLocalEffectStylesAsync();
  records=styles.map(s=>({name:s.name,id:s.id,type:s.type}));
}
function checked(items,total){
  const next=input.offset+items.length;
  const result={kind:input.kind,total,items,nextOffset:next<total?next:null};
  if(JSON.stringify(result).length>14000)throw Error("返回内容过长，请减小每页数量");
  return result;
}
return checked(records.slice(input.offset,input.offset+input.limit),records.length);
