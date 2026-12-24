import {test} from 'node:test';
import assert from 'node:assert/strict';
import {execFileSync} from 'node:child_process';
import {mkdtempSync,rmSync,unlinkSync,existsSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {setTimeout as sleep} from 'node:timers/promises';
import {connect,exe} from '../scripts/client.mjs';
import {connectCodex} from '../scripts/codex-client.mjs';

test('Same initialized stdio session follows two verified installs', {timeout:90000}, async t=>{
  const home=mkdtempSync(join(tmpdir(),'LutraDesign-Upgrade-'));
  const env={...process.env,USERPROFILE:home,HOME:home,CODEX_HOME:join(home,'.codex')};
  const next=join(home,process.platform==='win32'?'next.exe':'next');
  const install=path=>execFileSync(path,['install'],{cwd:home,env,windowsHide:true});
  t.after(async()=>{
    // Remove the temporary registration so Windows releases the binary.
    const config=join(env.CODEX_HOME,'config.toml');
    if(existsSync(config))unlinkSync(config);
    await sleep(1200);
    rmSync(home,{recursive:true,force:true,maxRetries:8});
  });
  execFileSync('go',['build','-mod=readonly','-trimpath','-buildvcs=false','-ldflags','-X lutradesign/internal/figma.Version=0.13.1-test','-o',next,'./cmd/lutradesign'],{windowsHide:true});
  install(exe);
  const codex=process.env.LUTRADESIGN_TEST_CODEX==='1';
  const {call,close,rpc,listTools}=codex?await connectCodex(env.CODEX_HOME,{testRegistration:true}):await connect(env);
  const names=async()=>codex?(await listTools()).sort():(await rpc('tools/list',{})).tools.map(t=>t.name).sort();
  try{
    const current=await call('status');
    assert.ok(current.listening);
    const tools=await names();
    assert.ok(tools.includes('lutradesign_documents'));
    for(const [path,expected] of [[next,'0.13.1-test'],[exe,current.version]]){
      install(path);
      let result;
      for(let i=0;i<15;i++){
        if(i)await sleep(800);
        result=await call('status');
        if(i===0)assert.equal(result.version,expected,'first call after installation');
        if(result.version===expected)break;
      }
      assert.equal(result.version,expected);
      assert.ok(result.listening);
      assert.deepEqual(await names(),tools);
      console.log(codex?'Codex registered':'stdio','version',result.version,tools.length,'tools');
    }
  }finally{await close()}
  if(codex){
    const fixed=join(env.CODEX_HOME,'lutradesign',process.platform==='win32'?'current.exe':'current');
    const get=()=>JSON.parse(execFileSync(fixed,['check'],{cwd:home,env,windowsHide:true,encoding:'utf8',timeout:40000}));
    install(next);
    const a=get();
    assert.equal(a.version,'0.13.1-test');
    assert.equal(a.ready,false);
    assert.equal(a.result.listening,true);
    assert.ok(a.tools.includes('lutradesign_pages'));
    install(exe);
    const b=get();
    assert.equal(b.version,execFileSync(exe,['version'],{windowsHide:true,encoding:'utf8'}).trim());
    assert.equal(b.ready,false);
    assert.deepEqual(a.tools,b.tools);
    console.log('fixed router switched and returned without an active plugin');
  }
});
