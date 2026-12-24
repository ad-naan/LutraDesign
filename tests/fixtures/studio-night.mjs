// Editable event poster used by both the simulated host and the desktop smoke test.
export function poster({document,pageId,fileKey}){
 const layers=[];
 function add(parent,key,kind,name,width,height,props){
  layers.push({key,kind,name,width,...(parent?{parent}:{}),...(height?{height}:{}),...props});
 }
 const frame=(p,k,n,w,h,props)=>add(p,k,'FRAME',n,w,h,props);
 const text=(p,k,n,w,t,size,lineHeight,fill,props={})=>add(p,k,'TEXT',n,w,0,{text:t,size,lineHeight,fill,...props});
 const dot=(key,x,y,d,props)=>add('sky',key,'ELLIPSE',key,d,d,{x,y,...props});
 const lime='#E2FF74',white='#FFFEF5';
 frame(null,'poster','Open Studio · 夜间开放日',780,440,{fill:'#191333',fillEnd:'#281A4D',clip:true,radius:24});
 frame('poster','sky','日落轨道',356,440,{x:424,y:0,clip:true});
 dot('orbitOuter',9,24,392,{stroke:'#635791',strokeWidth:1});
 dot('orbitInner',39,54,332,{stroke:'#8B77BF',strokeWidth:1});
 dot('sun',68,83,274,{fill:'#FFEF91',fillEnd:'#FF7055'});
 dot('moon',148,38,216,{fill:'#241942',fillEnd:'#503688'});
 dot('orbitLight',35,151,18,{fill:lime});
 dot('star',119,60,7,{fill:white});
 dot('planet',285,352,30,{fill:'#DCBAFF'});
 for(let i=0;i<9;i++)add('sky','line'+i,'RECTANGLE','余晖 '+(i+1),300,1+i*0.8,{x:54,y:255+i*12,fill:'#271B4C'});
 frame('poster','content','活动信息',394,352,{x:44,y:44,layout:'VERTICAL',main:'SPACE_BETWEEN',cross:'MIN'});
 frame('content','brand','活动系列',320,24,{layout:'HORIZONTAL',cross:'CENTER',gap:12});
 add('brand','indicator','ELLIPSE','标识',11,11,{fill:lime});
 text('brand','series','期号',280,'OPEN STUDIO    /    03',13,20,lime,{tracking:1.9,style:'Bold'});
 frame('content','intro','主题',394,128,{layout:'VERTICAL',gap:14});
 text('intro','title','活动标题',394,'夜间开放日',56,78,white,{style:'Bold',tracking:-1});
 text('intro','description','活动介绍',394,'一场关于字形、光影与空间的对谈。',18,30,'#D5CCE8');
 frame('content','details','时间及预约',392,54,{layout:'HORIZONTAL',cross:'CENTER',gap:24});
 frame('details','cta','预约按钮',148,52,{layout:'HORIZONTAL',main:'CENTER',cross:'CENTER',fill:lime,radius:26});
 text('cta','action','按钮文字',128,'预约席位',17,26,'#191333',{style:'Bold',align:'CENTER'});
 text('details','date','活动时间',210,'12.18   /   19:30',17,28,white,{style:'Medium',tracking:0.8});
 return {document,pageId,fileKey,layers};
}
