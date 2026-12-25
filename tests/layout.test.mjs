import {test} from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';

const check = new Function(readFileSync(new URL('../internal/figma/layout.js',import.meta.url),'utf8')+'\nreturn checkLayout;')();
function solid(v){return [{type:'SOLID',color:{r:v,g:v,b:v}}]}
function scene(){
  const root={type:'FRAME',id:'root',fills:solid(1),clipsContent:true,
    absoluteBoundingBox:{x:0,y:0,width:390,height:844}};
  const text=(id,y)=>({type:'TEXT',id,parent:root,characters:id,fontSize:16,fills:solid(0),
    absoluteBoundingBox:{x:10,y,width:100,height:20}});
  const a=text('title',10),b=text('subtitle',30);
  root.children=[a,b];
  return {root,a,b};
}
test('flag overlapping siblings even when audit reads one node; ignore touching and hidden text',()=>{
  const {root,a,b}=scene();
  assert.deepEqual(check([a,b],root),[]);
  b.absoluteBoundingBox.y=20;
  assert.deepEqual(check([b],root),[{id:b.id,otherId:a.id,reason:'text_overlap_risk'}]);
  a.visible=false;
  assert.deepEqual(check([a,b],root),[]);
});
test('estimate contrast for plain backgrounds, not images or intervening shapes',()=>{
  const {root,a,b}=scene();
  b.fills=solid(0.5);
  const [warning]=check([b],root);
  assert.equal(warning.reason,'low_contrast');
  assert.equal(warning.ratio,3.98);
  b.fontSize=24;
  assert.deepEqual(check([b],root),[]);
  b.fontSize=16;
  root.children.splice(1,0,{type:'RECTANGLE',absoluteBoundingBox:b.absoluteBoundingBox});
  assert.deepEqual(check([b],root),[]);
  root.fills=[{type:'IMAGE'}];
  a.opacity=0.1;
  assert.deepEqual(check([a],root),[]);
  root.fills=solid(1);
  assert.equal(check([a],root)[0].reason,'low_contrast');
});
test('preserve clipping warning and ignore hidden subtrees',()=>{
  const {root,a}=scene();
  a.absoluteBoundingBox.x=-12;
  assert.equal(check([a],root)[0].reason,'clip_risk');
  root.visible=false;
  assert.deepEqual(check([a],root),[]);
});
