const styleFields=[
 ["paintStyleId","PAINT","setFillStyleIdAsync","fillStyleId"],
 ["textStyleId","TEXT","setTextStyleIdAsync","textStyleId"],
 ["effectStyleId","EFFECT","setEffectStyleIdAsync","effectStyleId"],
 ["gridStyleId","GRID","setGridStyleIdAsync","gridStyleId"]
];
async function prepareBindings(input){
 const styles=new Map(),numbers=new Map(),modes=[];
 for(const l of input.layers){
  for(const [field,kind] of styleFields){
   const id=l[field];
   if(!id)continue;
   if(!styles.has(id))styles.set(id,await figma.getStyleByIdAsync(id));
   const s=styles.get(id);
   if(!s||s.remote||s.type!==kind)throw Error("找不到本地样式 "+kind);
   if(kind==="TEXT")await figma.loadFontAsync(s.fontName);
  }
  for(const prop of Object.keys(l.numberVariables||{})){
   const id=l.numberVariables[prop];
   if(numbers.has(id))continue;
   const v=await figma.variables.getVariableByIdAsync(id);
   if(!v||v.remote||v.resolvedType!=="FLOAT")throw Error("请指定本地数值变量");
   numbers.set(id,v);
  }
 }
 for(const id of Object.keys(input.modes||{})){
  const collection=await figma.variables.getVariableCollectionByIdAsync(id);
  if(!collection||collection.remote||!collection.modes.some(m=>m.modeId===input.modes[id]))throw Error("变量集合或模式无效");
  modes.push([collection,input.modes[id]]);
 }
 return {styles,numbers,modes};
}
async function bindScene(input,keys,bindings){
 const root=keys.get(input.layers[0].key);
 for(const [collection,modeId] of bindings.modes)root.setExplicitVariableModeForCollection(collection,modeId);
 for(const l of input.layers){
  const n=keys.get(l.key);
  for(const [field,kind,setter,attr] of styleFields){
   if(!l[field])continue;
   checkPage(input);
   await n[setter](l[field]);
   if(n[attr]!==l[field])throw Error("未能绑定 "+kind);
  }
  for(const key of Object.keys(l.numberVariables||{})){
   const id=l.numberVariables[key];
   n.setBoundVariable(key,bindings.numbers.get(id));
   if(!n.boundVariables[key]||n.boundVariables[key].id!==id)throw Error("未能绑定变量 "+key);
  }
 }
}
