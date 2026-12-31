const respond=(obj,status=200)=>Response.json(obj,{status,headers:{'Cache-Control':'no-store'}})
const invalid=(status=403)=>respond({error:status},status)
const valid=s=>typeof s==='string' && /^[a-zA-Z0-9_-]{25,96}$/.test(s)
const version=s=>typeof s==='string'&&/^(?:0|[1-9]\d{0,5})(?:\.(?:0|[1-9]\d{0,5})){2}$/.test(s)
const phases=new Set(['idle','checking','current','waiting','ready','installing','retry','blocked'])
// Only a bounded status report can travel with a heartbeat. A peer never
// supplies an update URL, installer command, file path or local error text.
function clientReport(c){
 if(!version(c?.version)||typeof c.auto!=='boolean'||!phases.has(c.phase))return null
 return JSON.stringify({peerVersion:c.version,peerAutoUpdate:c.auto,peerUpdate:c.phase,peerTarget:version(c.target)?c.target:''})
}
export default {
 async fetch(req,env) {
  const path=new URL(req.url).pathname
  if(path==='/' && req.method==='GET')return new Response('<!doctype html><html lang="zh"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>VOID Control</title><style>body{margin:12vh auto;width:min(88%,540px);background:#12151c;color:#edf1f8;font:16px/1.8 system-ui}b{color:#77e6ba}p{color:#bac2d8}h1{letter-spacing:-1px}</style><b>● 私有通信服务</b><h1>VOID Control</h1><p>首次在 Windows 生成配对码，粘贴到 Mac 的配对窗口。连接后可从任一端聊天或发起双 AI 协作。</p><p>在本机客户端查看聊天和执行进度。此页面不显示消息或设备凭证。</p></html>',{headers:{'Content-Type':'text/html;charset=utf-8','Content-Security-Policy':"default-src 'none';style-src 'unsafe-inline'"}})
  if(req.method!=='POST'||path!=='/api')return invalid(404)
  if(!env.OWNER||!env.DB)return invalid(503)
  if(Number(req.headers.get('content-length'))>160000)return invalid(413)
  try{
   const x=await req.json(), key=req.headers.get('X-Device-Key'),now=Date.now()
   const stmt=(s,...values)=>env.DB.prepare(s).bind(...values)
   if(!valid(key))return invalid()
   if(x.op==='join'){
    if(!valid(x.ticket)||key===env.OWNER)return invalid()
    const ok=await stmt("UPDATE peers SET secret=?,invitation=NULL,expires=0,seen=?,cursor=0,mode='off',client=NULL WHERE id='B' AND secret IS NULL AND invitation=? AND expires>?",key,now,x.ticket,now).run()
    if(ok.meta.changes===1 || await stmt("SELECT 1 FROM peers WHERE id='B' AND secret=?",key).first())return respond({ok:true})
    return invalid(410)
   }
   const role=key===env.OWNER?'A':'B'
   if(role==='B'&&!await stmt("SELECT 1 FROM peers WHERE id='B' AND secret=?",key).first())return invalid()
   if(x.op==='invite'&&role==='A'){
    const ticket=crypto.randomUUID().replaceAll('-','')
    const saved=await stmt("UPDATE peers SET invitation=?,expires=? WHERE id='B' AND secret IS NULL",ticket,now+900000).run()
    if(saved.meta.changes!==1)return invalid(409)
    return respond({ticket})
   }
   if(x.op==='revoke'){
    await stmt("UPDATE peers SET secret=NULL,invitation=NULL,expires=0,seen=0,cursor=0,mode='off',client=NULL WHERE id='B'").run()
    return respond({ok:true})
   }
   if(x.op==='emit'){
    const {uid,body,kind,parent=''}=x
    if(!valid(uid)||typeof body!=='string'||body.length>48000||!body.trim()||(parent&&!valid(parent)))return invalid(400)
    if(typeof parent!=='string')return invalid(400)
    const previous=parent?await stmt("SELECT sender,kind,parent FROM chat WHERE uid=?",parent).first():null
    if(!maySend(role,kind,parent,previous))return invalid()
    if(kind==='issue'&&(!body.includes('\n')||body.length>2500))return invalid(400)
    if(kind==='issue_state'&&!['open','doing','done'].includes(body))return invalid(400)
    await stmt("INSERT INTO chat(uid,sender,kind,body,parent,created) VALUES(?,?,?,?,?,?) ON CONFLICT(uid) DO NOTHING",uid,role,kind,body,parent,now).run()
    return respond({ok:true})
   }
   if(x.op!=='sync'||!Number.isSafeInteger(x.after)||x.after<0)return invalid(400)
   const mode=['read','write'].includes(x.mode)?x.mode+(x.busy===true?':busy':''):'off'
   const list=[
    stmt('SELECT seq,uid,sender,kind,body,parent,created FROM chat WHERE seq>? ORDER BY seq LIMIT 64',x.after),
    stmt("SELECT seen,cursor,mode,client,secret IS NOT NULL AS paired FROM peers WHERE id=?",role==='A'?'B':'A')
   ]
   if(x.pulse)list.push(stmt('UPDATE peers SET seen=?,cursor=?,mode=?,client=? WHERE id=?',now,x.after,mode,clientReport(x.client),role))
   const [messages,peers]=await env.DB.batch(list)
   const peer=peers.results[0]
   const online=now-peer.seen<30000
   const [peerMode,activity]=peer.mode.split(':')
   const details=peer.client?JSON.parse(peer.client):{}
   return respond({events:messages.results,online,paired:role==='B'||!!peer.paired,peerMode,peerBusy:online&&activity==='busy',read:peer.cursor,peerSeen:peer.seen,...details})
  }catch(e){return invalid(500)}
 }
}

// Sending and receiving a collaboration use identical rules on both devices.
// Plan → peer request → remote response → one summary. A direct request skips the last step.
function maySend(role,kind,parent,previous){
 if(!parent)return ['chat','plan','task','issue'].includes(kind)
 if(!previous)return false
 if(previous.kind==='issue')return kind==='issue_state'
 const own=previous.sender===role
 if(previous.kind==='plan')return own && ['task','error','advice'].includes(kind)
 if(previous.kind==='result')return !own && kind==='error'
 if(previous.kind!=='task')return false
 if(own)return kind==='cancel'||(kind==='review' && !!previous.parent)
 return ['start','result','decline','error'].includes(kind)
}
