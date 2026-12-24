checkPage(input);
const api=figma.variables;
const all=await api.getLocalVariableCollectionsAsync();
checkPage(input);
const prior=all.filter(c=>c.name===input.name);
if(prior.length)return {status:"review_existing",ids:prior.map(c=>c.id)};
let collection;
try{
 collection=api.createVariableCollection(input.name);
 collection.renameMode(collection.defaultModeId,input.modes[0]);
 const modes=[collection.defaultModeId];
 for(const mode of input.modes.slice(1))modes.push(collection.addMode(mode));
 const items=[];
 for(const [kind,values] of [["COLOR",input.colors],["FLOAT",input.numbers]]){
  for(const name of Object.keys(values||{}).sort()){
   const variable=api.createVariable(name,collection,kind);
   values[name].forEach((value,i)=>{
    const v=kind==="FLOAT"?value:{r:parseInt(value.slice(1,3),16)/255,g:parseInt(value.slice(3,5),16)/255,b:parseInt(value.slice(5,7),16)/255,a:1};
    variable.setValueForMode(modes[i],v);
   });
   items.push({name,id:variable.id,type:kind});
  }
 }
 figma.commitUndo();
 return {status:"created",id:collection.id,modes:collection.modes,items};
}catch(err){
 if(collection){
  try{collection.remove()}catch(e){throw Error("请检查未完成的变量集合 "+collection.id+" "+String(err))}
 }
 throw Error("变量创建失败，请检查权限、模式数量和变量名称。"+String(err));
}
