// Real installed adapters and shared service. Only the plugin's poller is simulated.
import {test} from 'node:test';
import assert from 'node:assert/strict';
import {execFileSync} from 'node:child_process';
import {mkdtempSync,existsSync,unlinkSync,readFileSync,rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {setTimeout as sleep} from 'node:timers/promises';
import {createHmac,createCipheriv,createHash,randomBytes} from 'node:crypto';
import {connect,exe} from '../scripts/client.mjs';
import {connectCodex} from '../scripts/codex-client.mjs';

function alive(pid){
 try{process.kill(pid,0);return true}catch(e){if(e.code==='ESRCH')return false;throw e}
}
async function exited(pid){
 for(let i=0;i<80;i++){if(!alive(pid))return;await sleep(100)}
 assert.fail('service did not retire');
}
function poller(home,{version,address}){
 const secret=readFileSync(join(home,'lutradesign/plugin/.pair'),'utf8');
 const session=randomBytes(16).toString('hex');
 async function poll(reply){
  const stamp=Math.floor(Date.now()/1000)+'.'+randomBytes(16).toString('hex');
  const mac=()=>createHmac('sha256',secret);
  const iv=createHash('sha256').update(stamp).digest().subarray(0,12);
  const cipher=createCipheriv('aes-256-gcm',mac().update('reply-key\n').digest(),iv);
  const body=Buffer.concat([cipher.update(JSON.stringify({session,protocol:2,version,reply})),cipher.final(),cipher.getAuthTag()]);
  const sig=mac().update('poll:'+stamp+'\n').update(body).digest('hex');
  const r=await fetch('http://'+address+'/v1/exchange',{method:'POST',body,headers:{Origin:'null','X-LutraDesign':sig,'X-LutraDesign-Stamp':stamp},signal:AbortSignal.timeout(2000)});
  assert.equal(r.status,200);
  const data=await r.text();
  assert.equal(r.headers.get('X-LutraDesign'),mac().update('job:'+stamp+'\n').update(data).digest('hex'));
  return JSON.parse(data);
 }
 return {session,poll};
}

test('multiple sessions share one daemon, protect active work, sleep and wake',{timeout:110000},async t=>{
 const base=mkdtempSync(join(tmpdir(),'LutraDesign-shared-'));
 const home=join(base,'.codex');
 const env={...process.env,HOME:base,USERPROFILE:base,CODEX_HOME:home,LUTRADESIGN_IDLE_SECONDS:'3'};
 const codex=process.env.LUTRADESIGN_TEST_CODEX==='1';
 const clients=[];
 t.after(async()=>{
  await Promise.all(clients.map(c=>c.close()));
  if(existsSync(join(home,'config.toml')))unlinkSync(join(home,'config.toml'));
  await sleep(900);
  rmSync(base,{recursive:true,force:true,maxRetries:10});
 });
 execFileSync(exe,['install'],{cwd:base,env,windowsHide:true});
 const bin=join(home,'lutradesign','bin',createHash('sha256').update(readFileSync(exe)).digest('hex')+(process.platform==='win32'?'.exe':''));
 const count=codex?3:6;
 const open=async()=>{
  const c=codex?await connectCodex(home,{testRegistration:true,idleSeconds:3}):await connect(env,'serve',bin);
  clients.push(c);
  const names=c.tools||((await c.rpc('tools/list',{})).tools.map(t=>t.name));
  assert.ok(names.includes('lutradesign_status'));
 };
 // Initialize Codex profiles sequentially to avoid concurrent bundled-skill setup.
 if(codex){for(let i=0;i<count;i++)await open()}
 else await Promise.all(Array.from({length:count},open));
 assert.equal(existsSync(join(home,'lutradesign/run/service.lock')),false,'tool discovery must not start a service');
 // Reproduce closure of the Codex instance that launched the service.
 const first=codex?[await clients[0].call('status'),...await Promise.all(clients.slice(1).map(c=>c.call('status')))]:await Promise.all(clients.map(c=>c.call('status')));
 let {servicePid:pid,address}=first[0];
 assert.ok(pid&&address&&alive(pid));
 assert.ok(first.every(v=>v.servicePid===pid&&v.address===address&&v.listening));
 console.log(count,codex?'Codex registrations':'stdio adapters','shared',pid,address);
 const {session,poll}=poller(home,first[0]);
 await poll();
 const pending=clients[1].call('selection',{fileKey:session});
 pending.catch(()=>{}); // surfaced below even if it settles while the host exits
 let job;
 for(let i=0;i<50;i++){job=await poll();if(job.id)break;await sleep(80)}
 assert.equal(job.op,'selection');
 await clients[0].close();
 await sleep(150);
 if(!alive(pid)){
  // Windows can tear down an entire app-server process tree on host exit.
  assert.ok(codex&&process.platform==='win32','ordinary adapter exit killed the shared service');
  const prev=job.id;
  job={};
  for(let i=0;i<35;i++){
   try{job=await poll();if(job.id)break}catch(e){if(!(e instanceof TypeError))throw e}
   await sleep(60)
  }
  assert.equal(job.op,'selection','interrupted read did not reconnect');
  assert.notEqual(job.id,prev);
  const current=await clients[2].call('status');
  console.log('recovered interrupted read after Windows host exit',pid,'->',current.servicePid);
  pid=current.servicePid;
 }
 await sleep(3700);
 assert.ok(alive(pid),'active call interrupted by idle expiry');
 await poll({id:job.id,data:{document:'Mock',pageId:'0:1',nodes:[]}});
 assert.equal((await pending).document,'Mock');
 assert.equal((await clients[2].call('status')).servicePid,pid);
 for(let i=0;i<28&&alive(pid);i++){
  try{await poll()}catch(e){if(!(e instanceof TypeError))throw e;break}
  await sleep(200);
 }
 await exited(pid);
 const second=await Promise.all(clients.slice(1).map(c=>c.call('status')));
 assert.ok(second[0].servicePid!==pid&&second.every(v=>v.servicePid===second[0].servicePid));
 console.log('retired',pid,'and woke',second[0].servicePid,'on the same sessions');
 await exited(second[0].servicePid);
});
