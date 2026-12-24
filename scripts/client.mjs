import {spawn} from 'node:child_process';
import {createInterface} from 'node:readline';
import {resolve} from 'node:path';
import {setTimeout as sleep} from 'node:timers/promises';

export const exe=resolve(process.env.LUTRADESIGN_BIN || (process.platform==='win32'
  ? 'dist/LutraDesign-Windows-x64.exe' : 'build/LutraDesign.app/Contents/MacOS/LutraDesign'));

export async function connect(env=process.env,mode='serve',program=exe){
  const proc=spawn(program,[mode],{env,windowsHide:true,stdio:['pipe','pipe','inherit']});
  const lines=createInterface({input:proc.stdout})[Symbol.asyncIterator]();
  const ended=new Promise(resolve=>proc.once('close',resolve));
  let shutdown;
  function close(){
    if(!shutdown){
      proc.stdin.end();
      const timer=setTimeout(()=>proc.kill(),5000);
      shutdown=ended.finally(()=>clearTimeout(timer));
    }
    return shutdown;
  }
  let seq=0;
  function send(method,params,id){
    proc.stdin.write(JSON.stringify({jsonrpc:'2.0',method,id,params})+'\n');
  }
  async function rpc(method,params){
    const id=++seq;
    send(method,params,id);
    const timer=setTimeout(close,60000);
    try{
      for(;;){
        const line=await lines.next();
        if(line.done)throw Error('LutraDesign closed before replying');
        const msg=JSON.parse(line.value);
        if(msg.id!==id)continue;
        if(msg.error)throw Error(msg.error.message);
        return msg.result;
      }
    }finally{clearTimeout(timer)}
  }
  async function call(name,args={}){
    const out=await rpc('tools/call',{name:'lutradesign_'+name,arguments:args});
    if(out.isError)throw Error(out.content[0].text);
    return out.structuredContent??out.content[0];
  }
  async function ready(){
    for(let i=0;i<48;i++){
      const status=await call('status');
      if(!status.listening)throw Error('本地监听失败，请检查配对文件和端口');
      if(status.connected)return status;
      await sleep(250);
    }
    throw Error('没有收到 LutraDesign Local 插件的连接');
  }
  try{
    const info=await rpc('initialize',{protocolVersion:'2025-06-18',capabilities:{},clientInfo:{name:'local-probe',version:'1'}});
    if(info.serverInfo.name!=='lutradesign')throw Error('Unexpected server');
    send('notifications/initialized',{});
    return {call,rpc,ready,close};
  }catch(e){close();throw e}
}
