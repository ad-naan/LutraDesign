// Same editable campaign as free-layout artboards and native Format variants.
export function campaign(target,imageRef){
 const paper='#F6F4ED',ink='#060608',orange='#FF6627';
 const layers=[{key:'poster',name:'Light Forms · 横版',kind:'FRAME',width:1000,height:560,fill:ink,clip:true}];
 function add(key,kind,name,x,y,width,height,props={},parent='poster'){
  layers.push({key,kind,name,parent,x,y,width,height,...props});
 }
 function text(key,name,x,y,width,content,size,style='Regular',props={},parent){
  add(key,'TEXT',name,x,y,width,undefined,{text:content,size,style,fill:paper,...props},parent);
 }
 add('art','RECTANGLE','生成主图 · 琥珀玻璃',440,0,560,560,{imageRef,fit:'FIT'});
 for(let i=0;i<3;i++)add('ring'+i,'ELLIPSE','标识环 '+(i+1),48+i*8,41,16,16,{stroke:orange,strokeWidth:2});
 text('brand','系列名',94,38,226,'OPEN STUDIO',17,'Bold',{tracking:2});
 text('issue','期号',340,39,90,'Nº  04',16,'Regular',{align:'RIGHT',fill:'#BDBAB6'});
 add('rule','RECTANGLE','分隔线',48,82,382,1,{fill:'#555450'});
 text('title','活动主题',42,120,395,'Light\nForms',118,'Bold',{tracking:-7,lineHeight:109});
 text('caption','副标题',48,376,390,'光的形态    /    数字艺术展',20,'Regular',{tracking:1});
 add('button','FRAME','预约入口',48,458,162,54,{layout:'HORIZONTAL',main:'CENTER',cross:'CENTER',fill:orange,radius:27});
 text('action','预约文案',undefined,undefined,132,'立即预约',18,'Bold',{align:'CENTER',fill:ink},'button');
 text('date','展期',235,473,200,'03.12 — 04.18',20,'Regular',{align:'RIGHT'});
 return {...target,layers};
}
export function formats(ids,imageRef){
 const edit=(key,props)=>({id:ids[key],...props});
 function edition(label,width,height,artY,side,titleY,size,captionY){
  return {label,width,height,edits:[
   edit('art',{x:(width-side)/2,y:artY,width:side,height:side,imageRef,fit:'FILL'}),
   edit('rule',{width:width-96}),edit('issue',{x:width-138}),
   edit('title',{original:'Light\nForms',text:'Light Forms',width:width-84,y:titleY,fontSize:size}),
   edit('caption',{y:captionY}),edit('button',{y:height-92}),
   edit('date',{x:width-248,y:height-77})
  ]};
 }
 return [edition('Light Forms · 方版',760,760,198,440,86,98,629),
  edition('Light Forms · 竖版',640,960,285,600,104,90,225)];
}
export function showcase(target,component){
 return {...target,focus:true,layers:[
  {key:'stage',kind:'FRAME',name:'Light Forms · 可切换实例',width:640,height:960},
  {key:'poster',parent:'stage',kind:'INSTANCE',name:'切换 Format 查看画幅',componentId:component.id,x:0,y:0}
 ]};
}
