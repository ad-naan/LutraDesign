// No model turns. Use a clean home by default, or opt into the installed registration.
import {spawn,execFileSync} from 'node:child_process';
import {once} from 'node:events';
import {createInterface} from 'node:readline';
import {resolve} from 'node:path';
import {existsSync,readFileSync} from 'node:fs';
import {homedir} from 'node:os';
import assert from 'node:assert/strict';
import {setTimeout as sleep} from 'node:timers/promises';
import {exe} from './client.mjs';

export async function connectCodex(home,{installed=false,selfTest=false,testRegistration=false,idleSeconds}={}){
if(installed)home=resolve(process.env.CODEX_HOME||resolve(homedir(),'.codex'));
assert.ok(existsSync(resolve(home,'lutradesign/plugin/.pair')),'Run dev-plugin first');
if(!installed&&!testRegistration)assert.ok(!existsSync(resolve(home,'config.toml')),'Use a clean dev-home');
const env=installed?process.env:{...process.env,HOME:home,USERPROFILE:home,CODEX_HOME:home};
const server='lutradesign';
const cwd=installed?process.cwd():home;
if(installed||testRegistration){
  const current=JSON.parse(execFileSync('codex',['mcp','get',server,'--json'],{windowsHide:true,encoding:'utf8',cwd,env}));
  assert.equal(current.enabled,true);
  assert.equal(current.transport.type,'stdio');
  assert.deepEqual(current.transport.args,['serve']);
  assert.equal(current.transport.env.CODEX_HOME,home);
  assert.ok(readFileSync(current.transport.command).equals(readFileSync(exe)),'Installed package differs from release build');
}
const overrides=installed||testRegistration?[]:[
  '-c','mcp_servers.lutradesign.env.CODEX_HOME='+JSON.stringify(home),
  '-c','mcp_servers.lutradesign.env.USERPROFILE='+JSON.stringify(home),
  '-c','mcp_servers.lutradesign.env.HOME='+JSON.stringify(home),
  '-c','mcp_servers.lutradesign.command='+JSON.stringify(exe),
  '-c','mcp_servers.lutradesign.args='+JSON.stringify([selfTest?'self-test':'serve'])];
if(testRegistration&&idleSeconds&&!installed)overrides.push('-c','mcp_servers.lutradesign.env.LUTRADESIGN_IDLE_SECONDS='+JSON.stringify(String(idleSeconds)));
const proc=spawn('codex',['app-server','-c','openai_base_url="http://127.0.0.1:1/v1"',...overrides],{env,cwd,windowsHide:true,stdio:['pipe','pipe','inherit']});
const lines=createInterface({input:proc.stdout})[Symbol.asyncIterator]();
let seq=0;
function send(method,params,id){proc.stdin.write(JSON.stringify({jsonrpc:'2.0',id,method,params})+'\n')}
async function rpc(method,params){
  const id=++seq;
  send(method,params,id);
  while(true){
    const line=await lines.next();
    if(line.done)throw Error('Codex closed');
    const msg=JSON.parse(line.value);
    if(msg.method&&msg.id!=null)throw Error('Unexpected server request '+msg.method);
    if(msg.id!==id)continue;
    if(msg.error)throw Error(msg.error.message);
    return msg.result;
  }
}
const timer=setTimeout(()=>proc.kill(),installed?180000:60000);
try{
  await rpc('initialize',{clientInfo:{name:'lutradesign-test',title:'LutraDesign',version:'1.0.0'},capabilities:{experimentalApi:true}});
  send('initialized',{});
  const {thread}=await rpc('thread/start',{ephemeral:true,cwd});
  const threadId=thread.id;
  let data;
  for(let i=0;i<30;i++){
    ({data}=await rpc('mcpServerStatus/list',{threadId,serverName:server}));
    if(data.length&&Object.keys(data[0].tools).length)break;
    await sleep(200);
  }
  assert.equal(data.length,1);
  assert.equal(data[0].name,server);
  assert.ok(!data[0].httpUrl);
  if(!Object.keys(data[0].tools).length)throw Error(data[0].toolsError||JSON.stringify(data[0].runtimeStatus));
  console.log('Codex MCP',data[0].name,Object.keys(data[0].tools).length,'tools');
  async function call(name,args={}){
    const r=await rpc('mcpServer/tool/call',{threadId,server,tool:'lutradesign_'+name,arguments:args});
    if(r.isError)throw Error(r.content[0].text);
    return r.structuredContent??r.content[0];
  }

  async function ready(){
    let status;
    for(let i=0;i<48;i++){
      status=await call('status');
      if(status.connected)return status;
      await sleep(250);
    }
    throw Error('Plugin disconnected '+JSON.stringify(status));
  }
  async function close(){
    clearTimeout(timer);
    if(proc.exitCode!==null||proc.signalCode!==null)return;
    const ended=once(proc,'close');
    proc.stdin.end();
    setTimeout(()=>proc.kill(),3000).unref();
    await ended;
  }
  async function listTools(){
    const state=await rpc('mcpServerStatus/list',{threadId,serverName:server});
    return Object.keys(state.data[0].tools);
  }
  return {call,ready,close,listTools,tools:Object.keys(data[0].tools)};
}catch(e){
  clearTimeout(timer);
  proc.kill();
  throw e;
}
}
