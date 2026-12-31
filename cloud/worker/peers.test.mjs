import test from 'node:test'
import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import {DatabaseSync} from 'node:sqlite'
import worker from './index.js'

function room(){
 const db=new DatabaseSync(':memory:')
 db.exec(readFileSync(new URL('../drizzle/0000_control.sql',import.meta.url),'utf8'))
 db.exec(readFileSync(new URL('../drizzle/0001_peer_client.sql',import.meta.url),'utf8'))
 const DB={
  prepare:sql=>({bind:(...args)=>{
   const stmt=db.prepare(sql)
   return {first:()=>stmt.get(...args),run:()=>({meta:stmt.run(...args)}),all:()=>({results:stmt.all(...args)}),sql}
  }}),
  batch:ops=>ops.map(op=>op.sql.startsWith("SELECT")?op.all():op.run())
 }
 const OWNER=crypto.randomUUID(),guest=crypto.randomUUID()
 const send=async(key,op,data={},status=200)=>{
  const req=new Request("https://local.invalid/api",{method:'POST',headers:{'X-Device-Key':key},body:JSON.stringify({op,...data})})
  const res=await worker.fetch(req,{DB,OWNER})
  assert.equal(res.status,status,op+' '+(data.kind||''))
  return res.json()
 }
 return {OWNER,guest,send,db}
}
test('version and permissions come from the paired peer, including a legacy client',async()=>{
 const {OWNER,guest,send,db}=room()
 try{
  const {ticket}=await send(OWNER,'invite')
  await send(guest,'join',{ticket})
  const beat=(key,mode,client)=>send(key,'sync',{after:0,pulse:true,mode,client})
  const read=key=>send(key,'sync',{after:0})
  const report={version:'0.8.0',auto:true,phase:'ready',target:'0.8.1',folder:'never share this'}
  await beat(OWNER,'write',report)
  const x=await beat(guest,'read',{version:'0.8.1',auto:false,phase:'current'})
  assert.equal(x.peerVersion,'0.8.0')
  assert.equal(x.peerTarget,'0.8.1')
  assert.equal(x.peerMode,'write')
  assert.equal(x.peerUpdate,'ready')
  assert.equal(x.peerAutoUpdate,true)
  assert.ok(x.peerSeen>0)
  assert.ok(!JSON.stringify(x).includes(report.folder))
  const y=await read(OWNER)
  assert.equal(y.peerVersion,'0.8.1')
  assert.equal(y.peerAutoUpdate,false)
  assert.equal(y.peerMode,'read')
  db.exec("UPDATE peers SET seen=1 WHERE id='B'")
  const stale=await read(OWNER)
  assert.equal(stale.online,false)
  assert.equal(stale.peerVersion,'0.8.1')
  await beat(guest,'off')
  assert.equal((await read(OWNER)).peerVersion,undefined)
  for (const invalid of [{version:'0.80'},{version:'1.0.0/unsafe'},{auto:'yes'},{phase:'custom'}]){
   await beat(guest,'write',{...report,...invalid})
   assert.equal((await read(OWNER)).peerVersion,undefined)
  }
  await beat(guest,'write',report)
  await send(OWNER,'revoke')
  const clear=await read(OWNER)
  assert.equal(clear.peerVersion,undefined)
  assert.equal(clear.peerSeen,0)
  assert.equal(clear.paired,false)
 }finally{db.close()}
})
for(const direction of ['A','B'])test('paired peer '+direction+' can initiate and close one round',async()=>{
 const {OWNER,guest,send,db}=room()
 try {
  const {ticket}=await send(OWNER,'invite')
  await send(guest,'join',{ticket})
  await send(crypto.randomUUID(),'join',{ticket},410)
  await send(OWNER,'invite',{},409)
  const [me,them]=direction==='A'?[OWNER,guest]:[guest,OWNER]
  const emit=async(key,kind,parent='',status=200)=>{
   const uid=crypto.randomUUID()
   await send(key,'emit',{kind,parent,uid,body:'worker unit test'},status)
   return uid
  }
  const plan=await emit(me,'plan')
  await emit(them,'task',plan,403)
  const task=await emit(me,'task',plan)
  await emit(me,'start',task,403)
  await emit(them,'cancel',task,403)
  await emit(them,'start',task)
  await emit(them,'result',task)
  await emit(them,'review',task,403)
  await emit(me,'review',task)
  const direct=await emit(them,'task')
  await emit(me,'decline',direct)
  await emit(me,'review',direct,403)
  const x=await send(them,'sync',{after:0,pulse:true,mode:'read',busy:true})
  assert.equal(x.events[0].sender,direction)
  assert.deepEqual(x.events.map(e=>e.kind),['plan','task','start','result','review','task','decline'])
  const y=await send(me,'sync',{after:x.events.at(-1).seq})
  assert.equal(y.online,true)
  assert.equal(y.peerMode,'read')
  assert.equal(y.peerBusy,true)
  assert.deepEqual(y.events,[])
  await send(them,'sync',{after:0,pulse:true,mode:'read',busy:false})
  assert.equal((await send(me,'sync',{after:0})).peerBusy,false)
  const issue=crypto.randomUUID()
  await send(me,'emit',{uid:issue,kind:'issue',body:'local test\nissue'})
  await send(them,'emit',{uid:crypto.randomUUID(),parent:issue,kind:'issue_state',body:'doing'})
  await send(them,'emit',{uid:crypto.randomUUID(),parent:issue,kind:'issue_state',body:'wrong'},400)
  await send(them,'emit',{uid:crypto.randomUUID(),parent:issue,kind:'task',body:'illegal'},403)
  await send(me,'emit',{uid:crypto.randomUUID(),parent:issue,kind:'issue_state',body:'done'})
  const more=await send(them,'sync',{after:x.events.at(-1).seq})
  assert.deepEqual(more.events.map(m=>m.kind),['issue','issue_state','issue_state'])
  await send(me,'revoke')
  await send(guest,'sync',{after:0},403)
  assert.equal((await send(OWNER,'sync',{after:0})).paired,false)
 } finally {db.close()}
})
