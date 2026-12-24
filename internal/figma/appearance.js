function switchVariant(n,properties){
 const current=n.variantProperties;
 if(!current)throw Error("实例没有可切换的变体。");
 const expected=Object.assign({},current,properties);
 for(const k of Object.keys(properties)){
  if(!Object.prototype.hasOwnProperty.call(current,k))throw Error("未知变体属性 "+k);
 }
 n.setProperties(properties);
 const actual=n.variantProperties||{};
 for(const k of Object.keys(expected)){
  if(actual[k]!==expected[k])throw Error("组件不存在该变体组合，请检查 "+k);
 }
}
function applyAppearance(n,l,parent){
 if(l.rotation)n.rotation=l.rotation;
 const s=l.shadow,effects=[];
 if(s){
  const color={r:parseInt(s.color.slice(1,3),16)/255,g:parseInt(s.color.slice(3,5),16)/255,b:parseInt(s.color.slice(5,7),16)/255,a:s.alpha};
  effects.push({type:s.inner?"INNER_SHADOW":"DROP_SHADOW",color,offset:{x:s.x,y:s.y},radius:s.blur,spread:s.spread||0,visible:true,blendMode:"NORMAL"});
 }
 if(l.blur)effects.push({type:"LAYER_BLUR",radius:l.blur,visible:true});
 if(effects.length)n.effects=effects;
 if(l.horizontal||l.vertical){
  if(parent.layoutMode==="NONE"){
   n.constraints={horizontal:l.horizontal||"MIN",vertical:l.vertical||"MIN"};
  }else{
   if(l.horizontal)n.layoutSizingHorizontal="FILL";
   if(l.vertical)n.layoutSizingVertical="FILL";
  }
 }
}
// Preserve only across synchronous plugin operations. Never undo a later user selection.
function keepSelection(page){
 const before=page.selection.slice();
 return ()=>{
  if(figma.currentPage.id!==page.id||before.some(n=>n.removed))return;
  const after=page.selection;
  if(after.length!==before.length||after.some((n,i)=>n.id!==before[i].id))page.selection=before;
 };
}
