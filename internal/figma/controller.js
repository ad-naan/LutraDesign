figma.showUI(__html__,{width:310,height:122,themeColors:true});
const created=new Set();
function inScope(id){
  return figma.currentPage.selection.some(n=>n.id===id)||created.has(id);
}
function documentInfo(){
  const page=figma.currentPage;
  return {pluginVersion:"__WD_VERSION__",document:figma.root.name,pageId:page.id,pageName:page.name};
}
function selection(){
  return Object.assign(documentInfo(),{nodes:figma.currentPage.selection.map(n=>({id:n.id,type:n.type,name:n.name,width:n.width,height:n.height}))});
}
async function exportNode(input){
  const n=await figma.getNodeByIdAsync(input.nodeId);
  if(!n||!("exportAsync" in n)) throw Error("请重新选择要导出的图层");
  const format=(input.defaultFormat||"png").toUpperCase();
  if(!["PNG","JPG","SVG","PDF"].includes(format))throw Error("导出格式不支持");
  const options={format};
  if(format==="PNG"||format==="JPG")options.constraint=input.preview?
    {type:"WIDTH",value:Math.min(1200,Math.max(1,Math.round(n.width)))}:
    {type:"SCALE",value:input.defaultScale||1};
  const bytes=await n.exportAsync(options);
  if(bytes.length>18*1024*1024)throw Error("图片过大，请降低导出倍率");
  return {format,data:figma.base64Encode(bytes)};
}
const handlers={document:documentInfo,selection,template,pages,review,prototype,create,image,components,tokens,styles,inspect,localize,audit,library,variants:copies,edit:copies,table:copies,preview:exportNode,export:exportNode};
figma.ui.onmessage=async job=>{
 const id=job.id;
 try{
   if(!/^[a-f0-9]{48}$/.test(id)||!Object.prototype.hasOwnProperty.call(handlers,job.op))throw Error("不支持的任务");
   const input=job.input||{};
   if(!["document","selection","template","library","pages","create","image","components","tokens"].includes(job.op)){
     const nodeId=input.target?input.target.nodeId:input.nodeId;
     if(!inScope(nodeId))throw Error("选区已变更，请重新选择目标画板。");
   }
   const result=await handlers[job.op](input);
   if(result.createdNodeIds && result.createdNodeIds.length){
     for(const node of result.createdNodeIds)created.add(node);
     figma.commitUndo();
   }
   if(["pages","review","prototype","edit"].includes(job.op)&&["created","updated"].includes(result.status))figma.commitUndo();
   figma.ui.postMessage({id,data:result});
 }catch(e){figma.ui.postMessage({id,error:String(e)})}
};
