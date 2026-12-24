// Run the packaged binary, generated plugin controller and UI. Only the Figma host and DOM are simulated.
import {test} from 'node:test';
import assert from 'node:assert/strict';
import {execFileSync} from 'node:child_process';
import {mkdtempSync,readFileSync,rmSync,mkdirSync,writeFileSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {runInNewContext} from 'node:vm';
import {createHmac,createCipheriv,createHash,randomBytes} from 'node:crypto';
import {connect,exe} from '../scripts/client.mjs';
import {connectCodex} from '../scripts/codex-client.mjs';
import {poster} from './fixtures/studio-night.mjs';

function scene(){
  let n=1;
  const page={name:'Page',type:'PAGE',id:'0:1',children:[]};
  function make(){
    const i=n++;
    const frame={id:i+':1',name:'Promo',type:'FRAME',parent:page,x:0,y:0,width:300,height:200,
      visible:true,locked:false,fills:[{type:'SOLID',color:{r:1,g:1,b:1}}],
      absoluteBoundingBox:{x:0,y:0,width:300,height:200},clipsContent:true,
      getPluginData(){return ''},setPluginData(){},findAllWithCriteria(){return this.children},clone:make,
      remove(){this.removed=true;page.children.splice(page.children.indexOf(this),1)},
      async exportAsync(opts){return Buffer.from(opts.format+'-'+this.name)}};
    frame.children=['你好 {name}','继续'].map((characters,j)=>({
      type:'TEXT',id:i+':'+(j+2),characters,parent:frame,fontName:{family:'Noto Sans SC',style:'Regular'},
      visible:true,width:110,height:24,fontSize:12,absoluteBoundingBox:{x:0,y:j*30,width:110,height:24},
      getRangeAllFontNames(){return [this.fontName]},
      remove(){this.removed=true;this.parent.children.splice(this.parent.children.indexOf(this),1)}
    }));
    page.children.push(frame);
    return frame;
  }
  const original=make();
  page.selection=[original];
  function build(type){
    const meta=new Map();
    const n1={id:(n++)+':1',type,name:type,width:100,height:100,parent:page,x:0,y:0,visible:true,
      async setReactionsAsync(links){this.reactions=links},
      async setFillStyleIdAsync(id){this.fillStyleId=id},
      setBoundVariable(k,v){this.boundVariables={...this.boundVariables,[k]:{id:v.id}}},
      resize(width,height){Object.assign(this,{width,height})},
      remove(){this.removed=true;this.parent.children.splice(this.parent.children.indexOf(this),1)},
      getPluginData(k){return meta.get(k)||''},setPluginData(k,v){meta.set(k,v)}};
    if(type==='FRAME')Object.assign(n1,{layoutMode:'NONE',children:[],
      appendChild(child){
        child.parent.children.splice(child.parent.children.indexOf(child),1);
        child.parent=this;this.children.push(child);
      },
      findAllWithCriteria(){return this.children.flatMap(c=>c.type==='FRAME'?c.findAllWithCriteria():c.type==='TEXT'?[c]:[])}
    });
    page.children.push(n1);
    return n1;
  }
  return {original,currentPage:page,root:{name:'Mock',children:[page]},mixed:Symbol(),ui:{},
    base64Decode:s=>Buffer.from(s,'base64'),
    createImage:bytes=>({hash:createHash('sha256').update(bytes).digest('hex'),async getSizeAsync(){return {width:1,height:1}}}),
    createVector:()=>build('VECTOR'),
    createComponentFromNode(n){page.selection=[];n.type='COMPONENT';n.createInstance=()=>build('INSTANCE');n.setReactionsAsync=async links=>{n.reactions=links};return n},
    combineAsVariants(parts){
      const set=build('FRAME');set.type='COMPONENT_SET';
      for(const n of parts){set.appendChild(n);n.variantProperties=Object.fromEntries(n.name.split(', ').map(p=>p.split('=')))}
      return set;
    },
    createFrame:()=>build('FRAME'),createText:()=>build('TEXT'),createRectangle:()=>build('RECTANGLE'),createEllipse:()=>build('ELLIPSE'),
    async listAvailableFontsAsync(){return [{fontName:{family:'Inter',style:'Regular'}}]},
    async getNodeByIdAsync(id){return page.children.find(n=>n.id===id)},
    undo:0,commitUndo(){this.undo++},async loadFontAsync(){},showUI(){},base64Encode:b=>b.toString('base64')};
}
test('安装包 → stdio → 本机 HTTP → 插件 UI → 插件主程序与模拟画板',{timeout:30000},async t=>{
  const cwd=mkdtempSync(join(tmpdir(),'LutraDesign-'));
  const home=join(cwd,'build','dev-home');
  const env={...process.env,HOME:home,USERPROFILE:home,CODEX_HOME:home};
  execFileSync(exe,['dev-plugin'],{windowsHide:true,cwd,env});
  const read=name=>readFileSync(join(home,'lutradesign','plugin',name),'utf8');
  const {call,rpc,ready,close,tools}=process.env.LUTRADESIGN_TEST_CODEX==='1'?await connectCodex(home,{selfTest:true}):await connect(env,'self-test');
  const timers=new Set();
  let stopped=false;
  t.after(async ()=>{
    stopped=true;
    for(const timer of timers)clearTimeout(timer);
    await close();
    rmSync(cwd,{recursive:true,force:true,maxRetries:4});
  });
  const names=['audit','components','connect','create','documents','edit','exports','image','inspect','library','localize','pages','preview','prototype','release','review','rules','selection','status','styles','table','template','tokens','variants'];
  assert.deepEqual((tools??(await rpc('tools/list',{})).tools.map(v=>v.name)).sort(),names.map(n=>'lutradesign_'+n));
  assert.equal((await call('status')).connected,false);
  await assert.rejects(call('selection'),/启动/);
  const {address}=await call('status');
  assert.match(address,/^127\.0\.0\.1:\d+$/);
  const endpoint='http://'+address+'/v1/exchange';
  const post=(key,origin,stamp=Math.floor(Date.now()/1000)+'.'+randomBytes(16).toString('hex'))=>{
    const mac=()=>createHmac('sha256',key);
    const iv=createHash('sha256').update(stamp).digest().subarray(0,12);
    const cipher=createCipheriv('aes-256-gcm',mac().update('reply-key\n').digest(),iv);
    const body=Buffer.concat([cipher.update(JSON.stringify({session:'0'.repeat(32)})),cipher.final(),cipher.getAuthTag()]);
    const signature=mac().update('poll:'+stamp+'\n').update(body).digest('hex');
    return fetch(endpoint,{method:'POST',headers:{Origin:origin,'X-LutraDesign':signature,'X-LutraDesign-Stamp':stamp},body});
  };
  assert.equal((await post('invalid','null')).status,403);
  assert.equal((await call('status')).state,'pairing_failed');
  assert.equal((await post(read('.pair'),'https://invalid.example')).status,403);
  function launch(figma){
  const window={},els={};
  const parent={postMessage({pluginMessage:job}){
    assert.ok(!Object.hasOwn(job,'code'));
    assert.ok(names.includes(job.op)||job.op==='export'||job.op==='document');
    figma.ui.onmessage(job);
  }};
  figma.ui.postMessage=pluginMessage=>window.onmessage({data:{pluginMessage},source:null});
  const html=read('ui.html');
  assert.equal(JSON.parse(read('manifest.json')).name,'LutraDesign Lab (测试)');
  assert.deepEqual(JSON.parse(read('manifest.json')).networkAccess,{allowedDomains:['none'],devAllowedDomains:Array.from({length:12},(_,i)=>47831+i).map(p=>'http://localhost:'+p)});
  runInNewContext(read('code.js'),{figma,__html__:html});
  runInNewContext(html.match(/<script>([\s\S]+)<\/script>/)[1],{
    parent,window,document:{querySelector:s=>els[s]??={style:{}}},crypto:{getRandomValues:crypto.getRandomValues.bind(crypto)},AbortController,TextEncoder,TextDecoder,
    clearTimeout,setTimeout(fn,ms){if(stopped)return;const timer=setTimeout(fn,ms===400?10:ms);timers.add(timer);return timer},
    fetch(url,args){if(url!=='http://localhost:47842/v1/exchange')throw Error('other port unavailable');return fetch(endpoint,{...args,headers:{...args.headers,Origin:'null'}})}
  });
  }
  const figma=scene();
  launch(figma);
  assert.ok((await ready()).connected);
  const stamp=Math.floor(Date.now()/1000)+'.'+randomBytes(16).toString('hex');
  assert.equal((await post(read('.pair'),'null',stamp)).status,409);
  assert.equal((await post(read('.pair'),'null',stamp)).status,403);
  const currentRules=await call('rules');
  const sampleRule={scope:'活动海报',name:'主按钮圆角',value:'使用 12 px 圆角'};
  const draft=await call('release',{revision:currentRules.revision,action:'save',edits:[{op:'add',rule:sampleRule}]});
  assert.equal(draft.pending,true);
  assert.deepEqual((await call('selection')).designRules.rules,[sampleRule]);
  assert.equal((await call('release',{revision:draft.revision,action:'discard'})).pending,false);
  const {nodes,fileKey,pageId,pluginVersion}=await call('selection');
  assert.equal(pluginVersion,(await call('status')).version);
  const connected=await call('documents');
  assert.equal(connected.items[0].document,'Mock');
  assert.equal(connected.items[0].fileKey,fileKey);
  assert.equal((await call('selection',{fileKey})).document,'Mock');
  await assert.rejects(call('selection',{fileKey:'b'.repeat(32)}),/重新获取/);
  const [{url,name}]=nodes;
  const lookup={fileKey,document:'Mock',pageId,selectionIds:[]};
  figma.currentPage.selection=[];
  assert.equal((await call('template',{...lookup,listOnly:true})).status,'matched');
  assert.equal(figma.currentPage.selection.length,0);
  await assert.rejects(call('template',{...lookup,pageId:'0:9'}),/页面/);
  assert.equal((await call('template',lookup)).frame.url,url);
  await assert.rejects(call('template',lookup),/选区/);
  figma.currentPage.selection=[figma.original.children[0]];
  assert.equal((await call('template',{...lookup,selectionIds:['1:2']})).frame.id,'1:1');
  assert.equal((await call('selection',{fileKey})).nodes[0].url,url);
  const source={url,name,pageId};
  const pages=await call('library',{fileKey,kind:'pages'});
  assert.equal(pages.total,1);
  assert.deepEqual(pages.items,[{id:pageId,name:'Page'}]);
  assert.equal(pages.nextOffset,null);
  assert.equal((await call('audit',{url})).items.length,3);
  const {rows,blocked}=await call('inspect',{url});
  assert.deepEqual(blocked,[]);
  const job={source,locales:['en'],adaptFonts:true,rows:rows.map((r,i)=>({...r,translations:{en:i?'Continue':'Hi {name}'}}))};
  const [copy]=(await call('localize',job)).results;
  assert.equal(copy.status,'created');
  assert.equal(figma.currentPage.children[1].children[0].fontName.family,'Inter');
  figma.currentPage.selection=[];
  const secondFrame=figma.currentPage.children[1];
  const prevBox=secondFrame.absoluteBoundingBox;
  secondFrame.absoluteBoundingBox={x:340,y:0,width:300,height:200};
  figma.viewport={bounds:{x:0,y:0,width:640,height:200}};
  assert.equal((await call('template',lookup)).status,'ambiguous');
  assert.equal((await call('template',{...lookup,name:'absent'})).status,'not_found');
  assert.equal(figma.currentPage.selection.length,0);
  const copyName=secondFrame.name;
  secondFrame.name=figma.original.name;
  assert.equal((await call('template',{...lookup,name})).total,2);
  assert.equal((await call('template',{...lookup,nodeId:'1:1'})).frame.url,url);
  secondFrame.name=copyName;
  figma.currentPage.selection=[];
  assert.equal((await call('template',{...lookup,name})).frame.url,url);
  figma.currentPage.selection=[];
  figma.viewport.bounds.width=300;
  assert.equal((await call('template',lookup)).reason,'viewport');
  assert.equal(figma.currentPage.selection[0],figma.original);
  secondFrame.absoluteBoundingBox=prevBox;
  delete figma.viewport;
  assert.equal((await call('inspect',{url:copy.url})).rows[0].text,'Hi {name}');
  assert.equal((await call('localize',job)).results[0].status,'review_existing');
  assert.equal((await call('variants',{source,outputs:[{label:'Blue',edits:[{id:'1:1',fill:'#0000FF'}]}]})).results[0].status,'created');
  assert.equal((await call('table',{source,csv:'label,1:3\nA,Go',originals:{'1:3':'继续'}})).results[0].status,'created');
  assert.equal(figma.currentPage.children.at(-1).children[1].characters,'Go');
  assert.deepEqual((await call('inspect',{url})).rows,rows);
  assert.equal(figma.undo,3);
  const preview=await call('preview',{url});
  assert.equal(preview.mimeType,'image/png');
  const exports={assets:[{url,name:'../CON'}],formats:['png','pdf','svg','jpg']};
  const {files}=await call('exports',exports);
  assert.equal(files.length,4);
  assert.ok(files.every(f=>f.startsWith(join(home,'Downloads','LutraDesign'))));
  assert.equal(readFileSync(files[0]).toString('base64'),preview.data);
  assert.notEqual((await call('exports',exports)).files[0],files[0]);
  await assert.rejects(call('inspect',{url:url.replace(fileKey,'a'.repeat(32))}),/重新获取/);
  figma.currentPage.selection=[];
  await assert.rejects(call('inspect',{url}),/选区/);
  await assert.rejects(call('inspect',{url:'https://www.figma.com/design/abc?node-id=1-1'}),/选中/);
  assert.equal(figma.undo,3);
  const initial=figma.currentPage.children.length;
  const sceneJob=poster(await call('selection'));
  await assert.rejects(call('create',{...sceneJob,pageId:'9:9'}),/页面/);
  const load=figma.loadFontAsync;
  figma.loadFontAsync=async()=>{throw Error('missing font')};
  await assert.rejects(call('create',sceneJob),/未能加载字体/);
  figma.loadFontAsync=async()=>{figma.root.name='changed'};
  await assert.rejects(call('create',sceneJob),/文件/);
  figma.root.name='Mock';figma.loadFontAsync=load;
  const createText=figma.createText;
  figma.createText=()=>{throw Error('simulated error')};
  await assert.rejects(call('create',sceneJob),/创建中止/);
  assert.equal(figma.currentPage.children.length,initial);
  figma.createText=createText;
  const [created]=(await call('create',sceneJob)).results;
  assert.equal(created.layerCount,sceneJob.layers.length);
  assert.equal(figma.currentPage.children.length,initial+1);
  assert.equal((await call('inspect',{url:created.url})).rows.length,5);
  figma.currentPage.children.at(-1).name='renamed';
  assert.equal((await call('create',sceneJob)).results[0].status,'review_existing');
  assert.deepEqual(figma.currentPage.selection,[]);
  assert.equal(figma.undo,4);
  const target={fileKey,document:'Mock',pageId};
  const folder=join(home,'generated_images');
  mkdirSync(folder);
  const path=join(folder,'sample.png');
  writeFileSync(path,Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=','base64'));
  await assert.rejects(call('image',{...target,path:join(home,'config.toml')}),/PNG/);
  await assert.rejects(call('image',{...target,path,pageId:'2:2'}),/页面/);
  const imported=await call('image',{...target,path});
  const {imageRef}=imported;
  assert.equal(imageRef,createHash('sha256').update(readFileSync(path)).digest('hex'));
  assert.deepEqual(Object.keys(imported).sort(),['height','imageRef','width']);
  const root={key:'base',kind:'FRAME',name:'Art',width:80,height:80};
  const [art]=(await call('create',{...target,layers:[{...root,imageRef,fit:'FIT'}]})).results;
  assert.deepEqual((await call('audit',{url:art.url})).items[0].imageModes,['FIT']);
  const components={...target,name:'Button',items:[{url,properties:{Size:'S'}},{url:copy.url,properties:{Size:'M'}}],interactions:[{from:1,to:2,trigger:'ON_CLICK',milliseconds:120}]};
  await assert.rejects(call('components',components),/选中/);
  figma.currentPage.selection=[figma.original];
  const [changed]=(await call('variants',{source,outputs:[{label:'Image',edits:[{id:'1:1',imageRef}]}]})).results;
  assert.deepEqual((await call('audit',{url:changed.url})).items[0].imageModes,['FILL']);
  assert.equal(figma.original.fills[0].type,'SOLID');
  const count=figma.currentPage.children.length;
  const combine=figma.combineAsVariants;
  figma.combineAsVariants=()=>{throw Error('simulate error')};
  await assert.rejects(call('components',components),/组件中止/);
  assert.equal(figma.currentPage.selection[0].id,'1:1');
  assert.equal(figma.currentPage.children.length,count);
  figma.combineAsVariants=combine;
  const [set]=(await call('components',components)).results;
  assert.equal(set.type,'COMPONENT_SET');
  assert.equal(figma.currentPage.selection[0].id,'1:1');
  assert.equal(set.items[1].properties.Size,'M');
  assert.equal(set.items[0].actions,1);
  assert.equal(set.items[1].actions,0);
  assert.equal((await call('components',components)).results[0].status,'review_existing');
  const [single]=(await call('components',{...target,name:'Icon',items:[{url}]})).results;
  const [example]=(await call('create',{...target,layers:[root,{key:'child',parent:'base',kind:'INSTANCE',name:'Icon',componentId:single.id}]})).results;
  assert.equal((await call('audit',{url:example.url})).items[1].type,'INSTANCE');
  const [icon]=(await call('create',{...target,layers:[root,{key:'v',parent:'base',kind:'VECTOR',name:'Arrow',path:'M 0 0 L 1 1',width:20,height:20,stroke:'#000000',rotation:15,horizontal:'MAX',shadow:{x:0,y:4,color:'#000000',alpha:0.2,blur:8}}]})).results;
  const v=(await call('audit',{url:icon.url})).items[1];
  assert.equal(v.rotation,15);
  assert.equal(v.constraints.horizontal,'MAX');
  assert.deepEqual(v.effects,['DROP_SHADOW']);
  const collections=[];
  figma.variables={
    getLocalVariableCollectionsAsync:async()=>collections,
    createVariableCollection(name){
      const c={id:'Collection:1',name,defaultModeId:'1',renameMode(){},remove(){collections.pop()}};
      collections.push(c);return c;
    },
    createVariable(name,c,kind){return {id:'VariableID:1:1',setValueForMode(){if(name==='fail')throw Error('limit')}}}
  };
  const tokens={...target,name:'Accent',modes:['Day'],colors:{accent:['#FF8822']}};
  await assert.rejects(call('tokens',{...tokens,colors:{fail:['#000000']}}),/变量创建失败/);
  assert.equal(collections.length,0);
  assert.equal((await call('tokens',tokens)).status,'created');
  assert.equal((await call('tokens',tokens)).status,'review_existing');
  assert.equal(collections.length,1);
  const revisions={'1:1':(await call('audit',{url})).items[0].revision};
  const update={source,revisions,inPlace:true,edits:[{id:'1:1',fill:'#882211'}]};
  const originalFills=figma.original.fills;
  figma.original.locked=true;
  await assert.rejects(call('edit',update),/锁定/);
  figma.original.locked=false;
  assert.deepEqual(figma.original.fills,originalFills);
  assert.equal((await call('edit',update)).status,'updated');
  await assert.rejects(call('edit',update),/已变化/);
  const audited=await call('audit',{url});
  assert.equal(audited.items[0].fills[0],'#882211');
  const edits=[{id:'1:1',fill:'#FFFF00'},{id:'1:2',name:'reject'}];
  Object.defineProperty(figma.original.children[0],'name',{set(value){if(value==='reject')throw Error('reject')}});
  await assert.rejects(call('edit',{...update,edits,revisions:Object.fromEntries(audited.items.slice(0,2).map(n=>[n.id,n.revision]))}),/已恢复/);
  assert.equal((await call('audit',{url})).items[0].fills[0],'#882211');
  const paints=[];
  figma.getLocalPaintStylesAsync=async()=>paints;
  figma.createPaintStyle=()=>{const p={id:'S:1',type:'PAINT',remove(){paints.pop()}};paints.push(p);return p};
  const styleJob={source,items:[{id:'1:1',name:'Ink',kind:'PAINT'}]};
  await assert.rejects(call('styles',{source,items:[...styleJob.items,{id:'3:1',name:'Other',kind:'PAINT'}]}),/来源/);
  assert.equal(paints.length,0);
  assert.equal((await call('styles',styleJob)).results[0].styleId,'S:1');
  assert.equal((await call('styles',styleJob)).results[0].status,'review_existing');
  figma.getStyleByIdAsync=async id=>paints.find(p=>p.id===id);
  figma.variables.getVariableByIdAsync=async id=>({id,resolvedType:'FLOAT'});
  figma.subtract=(nodes,p)=>{
    const n=figma.createFrame();p.appendChild(n);nodes.forEach(c=>n.appendChild(c));n.type='BOOLEAN_OPERATION';n.booleanOperation='SUBTRACT';return n;
  };
  const circle={kind:'ELLIPSE',width:32,height:32,name:'Circle',parent:'base',fill:'#FFFFFF'};
  const [board]=(await call('create',{...target,layers:[{...root,paintStyleId:'S:1',numberVariables:{width:'VariableID:1:1'}},{...circle,key:'a'},{...circle,key:'b'}],
    compounds:[{key:'cut',operation:'SUBTRACT',inputs:['a','b'],name:'Cut'}],links:[{key:'base',trigger:'ON_CLICK',action:'NAVIGATE',destinationId:art.id}]})).results;
  const boardInfo=(await call('audit',{url:board.url})).items;
  assert.equal(boardInfo[0].paintStyleId,'S:1');
  assert.deepEqual(boardInfo[0].bindings,['width']);
  assert.equal(boardInfo[0].transitions[0].targets[0].id,art.id);
  assert.equal(boardInfo[1].operation,'SUBTRACT');
  const boardSource={url:board.url,name:board.name,pageId};
  const link={key:'source',trigger:'AFTER_TIMEOUT',delayMs:2000,action:'NAVIGATE',destinationId:art.id,transition:'PUSH',milliseconds:400,direction:'LEFT'};
  const bind={source:boardSource,document:'Mock',nodeId:board.id,revision:boardInfo[0].revision,links:[link]};
  await assert.rejects(call('prototype',{...bind,links:[{...link,direction:'UP'}]}),/方向/);
  assert.equal((await call('prototype',bind)).count,2);
  await assert.rejects(call('prototype',bind),/版本/);
  const reaction=(await call('audit',{url:board.url})).items[0].transitions[1];
  assert.equal(reaction.delayMs,2000);
  assert.equal(reaction.targets[0].transition.direction,'LEFT');
  const note={source:boardSource,action:'add',id:'n1',message:'Review alignment'};
  assert.equal((await call('review',note)).item.resolved,false);
  assert.equal((await call('review',note)).status,'review_existing');
  await call('review',{source:boardSource,action:'resolve',id:'n1'});
  assert.equal((await call('review',{source:boardSource,action:'list'})).items[0].resolved,true);
  figma.createPage=()=>{const p={id:'0:2',type:'PAGE',children:[],selection:[]};figma.root.children.push(p);return p};
  figma.setCurrentPageAsync=async page=>{figma.currentPage=page};
  const createPage={...target,action:'create',name:'Archive'};
  const added=await call('pages',createPage);
  assert.equal(added.status,'created');
  assert.equal((await call('pages',createPage)).status,'review_existing');
  await call('pages',{...target,action:'switch',destinationId:added.id});
  await assert.rejects(call('pages',createPage),/页面/);
  await call('pages',{...target,pageId:added.id,action:'rename',name:'Final',previousName:'Archive'});
  await call('pages',{...target,pageId:added.id,action:'switch',destinationId:pageId});
  assert.equal(figma.root.children[1].name,'Final');
  const other=scene();
  figma.currentPage.selection=[figma.original];
  const restruct=async (label,structure)=>(await call('variants',{source,outputs:[{label,structure}]})).results[0];
  const reduced=await restruct('Reduced',[{action:'remove',ids:['1:2']},{action:'lock',ids:['1:3']}]);
  assert.equal(reduced.status,'created');
  assert.equal(figma.original.children.length,2);
  assert.equal((await figma.getNodeByIdAsync(reduced.id)).children.length,1);
  assert.equal((await figma.getNodeByIdAsync(reduced.id)).children[0].locked,true);
  const before=figma.currentPage.children.length;
  assert.equal((await restruct('No root',[{action:'remove',ids:['1:1']}])).status,'failed');
  assert.equal(figma.currentPage.children.length,before);
  figma.createStar=()=>{const n=figma.createEllipse();n.type='STAR';return n};
  const text=figma.createText;
  figma.createText=()=>Object.assign(text(),{setRangeFills(start,end,fills){this.testRun={start,end,fills}}});
  const title={key:'title',kind:'TEXT',name:'Label',width:80,parent:'base',text:'A🌸B',runs:[{start:1,end:3,fill:'#FF0000'}]};
  const star={key:'star',parent:'base',kind:'STAR',name:'Star',points:6,width:36,height:36,mask:'ALPHA',gradient:{type:'RADIAL',stops:[{color:'#FFFFFF',position:0},{color:'#0000FF',position:1,alpha:0}]}};
  await assert.rejects(call('create',{...target,layers:[root,{...title,runs:[{start:1,end:2,size:18}]}]}),/UTF-16/);
  const [styled]=(await call('create',{...target,layers:[root,star,title]})).results;
  const [s,txt]=(await figma.getNodeByIdAsync(styled.id)).children;
  assert.equal(s.maskType,'ALPHA');
  assert.equal(s.fills[0].gradientStops[1].color.a,0);
  assert.equal(s.pointCount,6);
  assert.equal(txt.testRun.end,3);
  const samples=[
    ['CN','中文','Noto Sans SC'],['zh-Hant','繁體','Noto Sans SC'],['JP','東京','Noto Sans JP'],
    ['ja','こんにちは','Noto Sans JP'],['KR','한국','Noto Sans KR'],['ko-KR','서울','Noto Sans KR'],
    ['RU','Привет','Inter'],['VN','Chào','Inter'],['vi-VN','Hello','Inter'],
    ['TH','สวัสดี','Noto Sans Thai'],['AR','العربية','Noto Sans Arabic'],['UR','اردو','Noto Sans Arabic'],
    ['HI','Hindi','Noto Sans Devanagari'],['hi-IN','नमस्ते','Noto Sans Devanagari'],
    ...['EN','ID','FIL','IT','PT','FR','ES','DE'].map(locale=>[locale,'Hello','Inter'])
  ];
  figma.listAvailableFontsAsync=async()=>[...new Set(samples.map(s=>s[2])),'Inter','Poppins'].map(family=>({fontName:{family,style:'Regular'}}));
  const localized=samples.map(([locale,text],i)=>({key:'f'+i,parent:'base',kind:'TEXT',name:locale,locale,width:100,text}));
  localized.push({...localized[0],key:'explicit',family:'Inter'});
  const [demo]=(await call('create',{...target,layers:[root,...localized]})).results;
  assert.deepEqual(Array.from((await figma.getNodeByIdAsync(demo.id)).children,n=>n.fontName.family),[...samples.map(s=>s[2]),'Inter']);
  assert.deepEqual((demo.fontFallbacks||[]).map(x=>x.key),[]);
  const thai={source,locales:['th'],rows:rows.map((r,i)=>({...r,translations:{th:i?'ต่อ':'สวัสดี {name}'}}))};
  for(const preserve of [false,true]){
    const [result]=(await call('localize',preserve?{...thai,adaptFonts:false}:thai)).results;
    assert.equal(result.status,'created');
    assert.equal((await figma.getNodeByIdAsync(result.id)).children[0].fontName.family,preserve?'Noto Sans SC':'Noto Sans Thai');
    assert.equal(figma.original.children[0].fontName.family,'Noto Sans SC');
  }
  other.root.name='Mock 2';
  other.original.name='Different selection';
  launch(other);
  let docs;
  for(let i=0;i<10;i++){
    await new Promise(r=>setTimeout(r,100));
    docs=await call('documents');
    if(docs.count===2)break;
  }
  assert.equal(docs.count,2);
  const second=docs.items.find(f=>f.document==='Mock 2').fileKey;
  assert.notEqual(second,fileKey);
  await assert.rejects(call('selection'),/多个文件/);
  assert.equal((await call('selection',{fileKey:second})).nodes[0].name,'Different selection');
  assert.equal((await call('selection',{fileKey})).document,'Mock');
  await assert.rejects(call('audit',{url:board.url.replace(fileKey,second)}),/选区/);
});
