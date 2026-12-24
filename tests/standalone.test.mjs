import {test} from 'node:test';
import assert from 'node:assert/strict';
import {execFileSync} from 'node:child_process';
import {mkdtempSync,existsSync,rmSync,readFileSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {setTimeout as sleep} from 'node:timers/promises';
import {connect,exe} from '../scripts/client.mjs';

test('独立配置、原生 stdio 握手与清理，不写 Codex 或全局技能目录', {timeout:45000},async t=>{
  const home=mkdtempSync(join(tmpdir(),'Lutra profile '));
  const env={...process.env,HOME:home,USERPROFILE:home,CODEX_HOME:join(home,'other'),LUTRADESIGN_IDLE_SECONDS:'2'};
  const run=cmd=>execFileSync(exe,[cmd],{env,encoding:'utf8',windowsHide:true});
  assert.throws(()=>run('connection-check'), e=>e.status===1 &&
    e.stderr.includes('01') && e.stderr.includes('Codex'));
  const guide=run('guided-setup');
  assert.match(guide,/通用模式/);
  assert.match(guide,/02/);
  assert.match(guide,/03/);
  const start=guide.indexOf('{'),end=guide.lastIndexOf('}');
  assert.ok(start>=0 && end>start,'安装向导应输出 JSON 配置');
  assert.match(guide.slice(0,start),/(?:^|\n)[ \t]*$/);
  assert.match(guide.slice(end+1),/^[ \t]*(?:\r?\n|$)/);
  const guidedConfig=JSON.parse(guide.slice(start,end+1));
  const base=join(home,'.lutradesign');
  const manifest=join(base,'lutradesign/plugin/manifest.json');
  assert.equal(JSON.parse(readFileSync(manifest)).name,'LutraDesign Local');
  assert.ok(existsSync(join(base,'skills/lutradesign/SKILL.md')));
  const portableConfig=JSON.parse(run('portable-setup'));
  assert.deepEqual(guidedConfig,portableConfig);
  const cfg=portableConfig.mcpServers.lutradesign;
  assert.deepEqual(cfg.args,['mcp']);
  assert.deepEqual(JSON.parse(run('mcp-setup')).mcpServers.lutradesign,cfg);
  const client=await connect(env,cfg.args[0],cfg.command);
  try {
    const {tools}=await client.rpc('tools/list',{});
    t.diagnostic(`${tools.length} tools`);
    assert.ok(tools.some(tool=>tool.name==='lutradesign_create'));
    assert.ok((await client.call('status')).listening);
    assert.throws(()=>run('connection-check'), e=>e.status===1 &&
      e.stdout.includes('本地 MCP 服务正常') && e.stderr.includes('Figma 插件未就绪') &&
      e.stderr.includes('02') && e.stderr.includes('03'));
    assert.deepEqual((await client.call('rules')).rules,[]);
  } finally {
    await client.close();
    await sleep(3200);
    run('mcp-remove');
    assert.ok(!existsSync(manifest));
    for(const dir of ['.agents','.codex','other']) assert.ok(!existsSync(join(home,dir)));
    rmSync(home,{recursive:true,force:true,maxRetries:5});
  }
});
