// Native interactions only between the variants created in a single request.
async function connectVariants(parts,interactions){
 const groups=new Map();
 for(const link of interactions||[]){
  const from=parts[link.from-1],to=parts[link.to-1];
  if(!groups.has(from))groups.set(from,[]);
  const transition=link.milliseconds?{type:"SMART_ANIMATE",easing:{type:"EASE_OUT"},duration:link.milliseconds/1000}:null;
  groups.get(from).push({trigger:{type:link.trigger},actions:[{type:"NODE",destinationId:to.id,navigation:"CHANGE_TO",transition}]});
 }
 for(const [n,links] of groups){
  const current=n.reactions||[];
  if(current.some(r=>r.trigger&&links.some(l=>l.trigger.type===r.trigger.type)))throw Error("原稿已有同类型交互，请先核对。");
  await n.setReactionsAsync(current.concat(links));
  for(const link of links){
   if(!n.reactions.some(r=>r.trigger&&r.trigger.type===link.trigger.type&&(r.actions||[]).some(a=>a.navigation==="CHANGE_TO"&&a.destinationId===link.actions[0].destinationId)))throw Error("交互写入后未能核对");
  }
 }
}
