const page=checkPage(input);
const marker="wd_components_v1";
const frames=input.items.map(item=>{
 const n=page.children.find(node=>node.id===item.nodeId);
 if(!n||n.type!=="FRAME"||n.locked||!inScope(n.id))throw Error("请选中当前页未锁定的顶层画板，或使用本次创建的画板。");
 return n;
});
const prior=page.children.filter(n=>["COMPONENT","COMPONENT_SET"].includes(n.type)&&n.getPluginData(marker)===input.key);
if(prior.length)return {createdNodeIds:[],results:[{status:"review_existing",ids:prior.map(n=>n.id)}]};
let count=0;
function measure(n){
 if(++count>12000)throw Error("组件内容过多，请分批创建。");
 if("children" in n)for(const c of n.children)measure(c);
}
for(const n of frames)measure(n);
const start=page.children.reduce((x,n)=>Math.max(x,n.x+n.width),0)+120;
const top=frames[0].y, gap=48, parts=[],createdNodes=[],positions=[];
let x=gap,y=gap,bottom=0,right=0;
for(let i=0;i<frames.length;i++){
 if(i&&i%input.columns===0){y=bottom+gap;x=gap}
 positions.push({x,y});
 bottom=Math.max(bottom,y+frames[i].height);
 right=Math.max(right,x+frames[i].width);
 x+=frames[i].width+gap;
}
if(right+gap>100000||bottom+gap>100000)throw Error("组件集超出尺寸限制，请调整列数或分组。");
const restore=keepSelection(page);
let restored=false;
try{
 for(let i=0;i<frames.length;i++){
  const copy=frames[i].clone();
  createdNodes.push(copy);
  copy.setPluginData("wd_scene_v1","");
  copy.name=input.items[i].name;
  const part=figma.createComponentFromNode(copy);
  createdNodes.push(part);
  part.name=input.items[i].name;
  part.x=start+positions[i].x;part.y=top+positions[i].y;
  parts.push(part);
 }
 let root=parts[0];
 if(parts.length>1){
  root=figma.combineAsVariants(parts,page);
  createdNodes.push(root);
  root.resize(right+gap,bottom+gap);
  for(let i=0;i<parts.length;i++){
   parts[i].x=positions[i].x;parts[i].y=positions[i].y;
  }
 }
 root.name=input.name;root.x=start;root.y=top;
 root.setPluginData(marker,input.key);
 restore();restored=true;
 if(input.interactions&&input.interactions.length)await connectVariants(parts,input.interactions);
 const items=parts.map((n,i)=>{
  const props=n.variantProperties||{};
  for(const k of Object.keys(input.items[i].properties||{})){
   if(props[k]!==input.items[i].properties[k])throw Error("变体属性不匹配 "+k);
  }
  return {id:n.id,name:n.name,properties:props,actions:(n.reactions||[]).length};
 });
 return {createdNodeIds:parts.length>1?[root.id,...parts.map(n=>n.id)]:[root.id],
  results:[{id:root.id,type:root.type,name:root.name,items,status:"created"}]};
}catch(e){
 const leftovers=[];
 for(const n of createdNodes.reverse()){
  try{if(!n.removed)n.remove()}catch(ignore){leftovers.push(n.id)}
 }
 throw Error("创建组件中止。"+String(e)+(leftovers.length?" 请核对 "+leftovers.join(","):""));
}finally{if(!restored)restore()}
