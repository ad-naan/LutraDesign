// Called inside the same closure as copies.js, after font loads, scope checks and patch validation.
function editOriginal(){
 const patches=input.outputs[0].edits;
 const before=[];
 for(const e of patches){
  const n=original(e.id);
  if(nodeRevision(n)!==input.revisions[e.id])throw Error("图层已变化，请重新检查 "+e.id);
  if(n.type==="TEXT"&&(e.text!==undefined||e.fontSize!==undefined)&&
   (n.fontSize===figma.mixed||n.textStyleId===figma.mixed||n.fills===figma.mixed||n.letterSpacing===figma.mixed||n.lineHeight===figma.mixed))throw Error("混排文字请在副本处理");
  const attrs=[];
  function save(k){
   if(n[k]===figma.mixed)throw Error("不支持直接更改混合属性 "+k);
   attrs.push([k,n[k]]);
  }
  for(const k of ["name","opacity","visible","fontSize","rotation","x","y"])if(e[k]!==undefined)save(k);
  if(e.text!==undefined)save("characters");
  if(e.fill||e.imageRef||e.imageFrom)save("fills");
  if(e.stroke)save("strokes");
  if(e.radius!==undefined)save("cornerRadius");
  if(e.gap!==undefined)save("itemSpacing");
  if(e.padding!==undefined)for(const k of ["paddingTop","paddingLeft","paddingRight","paddingBottom"])save(k);
  if(e.path)save("vectorPaths");
  const size=e.width!==undefined||e.height!==undefined||e.path?[n.width,n.height]:null;
  before.push({n,e,attrs,size});
 }
 const changed=[];
 try{
  for(const row of before){
   changed.push(row);
   patch(row.n,row.e);
  }
  const ids=changed.map(row=>row.n.id);
  const warnings=checkLayout(index(root).nodes.filter(n=>n.type==="TEXT"&&n.characters),root);
  return {status:"updated",id:root.id,mutatedNodeIds:ids,warnings:warnings.slice(0,12),warningCount:warnings.length};
 }catch(err){
  const failures=[];
  for(const {n,attrs,size} of changed.reverse()){
   for(const [key,value] of attrs.reverse()){try{n[key]=value}catch(e){failures.push(n.id)}}
   if(size)try{n.resize(size[0],size[1])}catch(e){failures.push(n.id)}
  }
  for(const {n} of changed)if(nodeRevision(n)!==input.revisions[n.id])failures.push(n.id);
  throw Error(String(err)+(failures.length?" 请撤销并核对 "+failures.join(","):" 本次变更已恢复。"));
 }
}
