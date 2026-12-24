// All operations are scoped to the newly constructed tree.
function compose(input,keys,made,rgb){
 const ops={UNION:"union",INTERSECT:"intersect",EXCLUDE:"exclude",SUBTRACT:"subtract",FLATTEN:"flatten"};
 for(const c of input.compounds||[]){
  const nodes=c.inputs.map(k=>keys.get(k));
  const parent=nodes[0].parent;
  if(nodes.some(n=>n.parent.id!==parent.id))throw Error("形状父级不一致");
  const index=Math.min(...nodes.map(n=>parent.children.findIndex(v=>v.id===n.id)));
  const out=figma[ops[c.operation]](nodes,parent,index);
  made.push(out);
  keys.set(c.key,out);
  out.name=c.name;
  if(c.fill)out.fills=[{type:"SOLID",color:rgb(c.fill)}];
 }
}
async function routeScene(input,keys){
 const groups=new Map();
 for(const l of input.links||[]){
  let action={type:l.action};
  if(l.destinationId){
   const dest=checkPage(input).children.find(n=>n.id===l.destinationId);
   if(!dest||dest.type!=="FRAME"||!inScope(dest.id))throw Error("目标画板需在当前页面选中或由本次会话创建。");
   const transition=l.transition?{type:l.transition,easing:{type:l.easing||"EASE_OUT"},duration:l.milliseconds/1000}:null;
   if(l.direction)Object.assign(transition,{direction:l.direction,matchLayers:false});
   action={type:"NODE",destinationId:dest.id,navigation:l.action,transition};
  }
  if(!groups.has(l.key))groups.set(l.key,[]);
  const trigger={type:l.trigger};
  if(l.trigger==="AFTER_TIMEOUT")trigger.timeout=l.delayMs/1000;
  if(l.trigger.startsWith("MOUSE_"))trigger.delay=(l.delayMs||0)/1000;
  if(["MOUSE_ENTER","MOUSE_LEAVE"].includes(l.trigger))trigger.deprecatedVersion=false;
  groups.get(l.key).push({trigger,actions:[action]});
 }
 for(const [key,links] of groups){
  checkPage(input);
  const node=keys.get(key);
  const previous=node.reactions||[];
  if(previous.some(r=>r.trigger&&links.some(l=>l.trigger.type===r.trigger.type)))throw Error("相同触发方式已有交互。");
  await node.setReactionsAsync(previous.concat(links));
  if(node.reactions.length!==previous.length+links.length)throw Error("交互没有完整写入");
  for(const link of links){
   const target=link.actions[0];
   if(!node.reactions.some(r=>r.trigger&&r.trigger.type===link.trigger.type&&(r.actions||[]).some(a=>a.type===target.type&&
     (target.type!=="NODE"||a.navigation===target.navigation&&a.destinationId===target.destinationId))))throw Error("原型目标未通过回读检查");
  }
 }
}
function nodeRevision(n){
 // A conflict detector, not an authentication secret. Include properties absent in the compact audit.
 const data=JSON.stringify([n.id,n.parent.id,n.name,n.type,n.locked,n.visible,n.opacity,n.width,n.height,n.x,n.y,n.rotation,
 n.fills,n.strokes,n.fillStyleId,n.strokeStyleId,n.boundVariables,n.cornerRadius,n.itemSpacing,n.paddingTop,n.paddingRight,n.paddingBottom,n.paddingLeft,
 n.type==="TEXT"?[n.characters,n.fontName,n.fontSize,n.textStyleId,n.lineHeight,n.letterSpacing]:null,
 n.reactions,n.type==="VECTOR"?n.vectorPaths:null]);
 let a=2166136261,b=5381;
 for(let i=0;i<data.length;i++){const c=data.charCodeAt(i);a=Math.imul(a^c,16777619);b=Math.imul(b,33)^c}
 return [a,b].map(x=>(x>>>0).toString(16).padStart(8,"0")).join("");
}
