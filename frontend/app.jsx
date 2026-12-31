import {useEffect,useState,useRef,useMemo} from 'react'
import {createRoot} from 'react-dom/client'
import {Bubble,Sender} from '@ant-design/x'
import {ConfigProvider,theme} from 'antd'
import {MessagesSquare, ListChecks, Laptop, Monitor, Plus, SlidersHorizontal, Power, Cable, ArrowUp, ChevronDown, Check, Link2, Unplug, UserRound, X, CircleStop, Copy, Radio, Terminal, PanelLeft, RefreshCw, ArrowUpRight, Sun, Moon, CheckCheck, Cloud, Command, ClipboardCheck} from 'lucide-react'
const modes={off:'仅聊天',read:'只读',write:'可开发',paused:'暂停'}
const types={chat:'群聊',plan:'给总指挥',task:'开发任务',start:'接单',result:'执行结果',error:'执行中止',review:'验收意见',advice:'回复',cancel:'请求取消',decline:'未接单'}
const routes=[['chat','群聊',MessagesSquare,'输入消息，和对方聊聊…'],['plan','总指挥',Command,'描述需求，交给指挥端回答或派单…'],['task','派给 Mac',Terminal,'下达一项由 Mac 执行的任务…']]
async function rpc(op,params={}){
 const r=await fetch('/local',{method:'POST',headers:{'X-Void-Control':'1','Content-Type':'application/json'},body:JSON.stringify({op,...params})})
 if(!r.ok)throw Error('本机客户端无法访问')
 const x=await r.json();if(x.error)throw Error(x.error);return x
}
function Mark(){return <svg viewBox="0 0 42 36" width="31" height="29" aria-hidden="true"><path fill="currentColor" d="M0 3h9l12 20 12-20h9L21 36Z"/><path fill="var(--mint)" d="M14 3h14l-7 12Z"/></svg>}
function Node({a,me,status,live}){
 const Icon=a?Monitor:Laptop
 return <div className="node"><div className={'avatar '+(a?'sky':'lime')}><Icon size={19}/><i className={live?'lit':''}/></div><div><strong>{a?'总指挥':'开发端'}</strong>{me&&<span className="tag">本机</span>}<small>{a?'Windows':'Mac'} · {status}</small></div></div>
}
function Diagram({ready,live}){
 return <svg aria-hidden="true" className="diagram" viewBox="0 0 380 124" fill="none">
  <defs><pattern id="dots" width="12" height="12" patternUnits="userSpaceOnUse"><circle cx="1" cy="1" r=".85" fill="currentColor" opacity=".37"/></pattern><radialGradient id="dim"><stop stopColor="white"/><stop offset="1" stopColor="white" stopOpacity="0"/></radialGradient><mask id="fade"><ellipse cx="190" cy="62" rx="191" ry="75" fill="url(#dim)"/></mask></defs>
  <rect width="380" height="124" fill="url(#dots)" mask="url(#fade)"/>
  <g stroke="var(--stroke)" fill="var(--plate)" strokeWidth="1.25"><rect x="52" y="29" width="72" height="65" rx="18" transform="rotate(-9 88 62)"/><rect x="256" y="29" width="72" height="65" rx="18" transform="rotate(9 292 62)"/></g>
  <g strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
  <g transform="translate(70 44) rotate(-9 18 18)" stroke="var(--sky)"><rect x="0" y="3" width="36" height="24" rx="4"/><path d="M18 27v6m-8 0h16M9 11l4 4-4 4m8 0h7"/></g>
  <g transform="translate(274 44) rotate(9 18 18)" stroke={live?'var(--mint)':'var(--muted)'}><rect x="2" y="4" width="32" height="22" rx="3"/><path d="M-2 27h40l-3 4H1Z"/></g></g>
  <path d="M134 62h112" stroke="var(--muted)" strokeDasharray="2 5"/>
  <circle cx="190" cy="62" r="19" fill="var(--base)" stroke="var(--stroke)"/>
  <g transform="translate(180 52)" stroke={ready?'var(--mint)':'var(--muted)'} strokeWidth="1.7" strokeLinecap="round"><path d="m6.6 13.4 6.8-6.8M8 6l3-3a4.2 4.2 0 0 1 6 6l-3 3m-2 2-3 3a4.2 4.2 0 0 1-6-6l3-3"/></g>
 </svg>
}
function Desk(){
 const [s,setS]=useState(null),[problem,setProblem]=useState(''),[taskView,view]=useState(false),[msg,type]=useState(''),[route,to]=useState('chat'),[active,lock]=useState(false),[side,toggle]=useState(false),[page,show]=useState(''),[code,setCode]=useState(''),[dir,folder]=useState(''),[mode,setMode]=useState('off'),[hint,note]=useState(''),[light,flip]=useState(localStorage.vcLight==='yes'),[closed,close]=useState(false)
 const scroll=useRef(null),stick=useRef(true),dia=useRef(null),timer=useRef(),input=useRef(null),last=useRef('')
 function notify(text){clearTimeout(timer.current);note(text);timer.current=setTimeout(()=>note(''),4200)}
 async function act(f){if(active)return;lock(true);try{await f()}catch(e){notify(e.message)}finally{lock(false)}}
 useEffect(()=>{let gone=false,t;async function load(){try{const data=await rpc('state');if(gone)return;let key=JSON.stringify(data);if(last.current!==key){last.current=key;setS(data)}setProblem('')}catch{if(!gone)setProblem('本机服务已停止，请重新打开 VOID Control。')}if(!gone)t=setTimeout(load,700)}load();return()=>{gone=true;clearTimeout(t)}},[])
 useEffect(()=>{if(page&&!dia.current.open)dia.current.showModal();if(!page&&dia.current?.open)dia.current.close()},[page])
 const events=useMemo(()=>[...(s?.events||[]),...(s?.Pending||[])],[s])
 const entries=taskView?events.filter(e=>['task','start','result','error','cancel','decline','review'].includes(e.kind)):events
 const recent=entries.at(-1)
 useEffect(()=>{if(scroll.current&&stick.current)scroll.current.scrollTop=scroll.current.scrollHeight},[recent?.uid,taskView])
 if(closed)return <div className="waiting">已退出 VOID Control，可以关闭此窗口。</div>
 if(!s)return <div className="waiting">{problem||'正在连接本机…'}</div>
 const a=s.Role==='A',ok=s.Connected&&!problem,paired=s.paired,live=ok&&paired&&s.online,peer=!paired?'未配对':!ok?'未知':!live?'离线':modes[s.peerMode]||'在线'
 const busy=s.Busy||s.Queued>0||s.Pending?.length>0
 const status=problem||s.Fault||s.Problem
 function open(which){toggle(false);note('');folder(s.Folder);setMode(s.Mode);setCode('');show(which)}
 function changeView(v){view(v);toggle(false);stick.current=true}
 async function invite(){setCode('');const data=await rpc('invite');setCode(data.code)}
 function connect(){open('pair');if(a&&!paired)act(invite)}
 function send(){
  const body=msg.trim();if(!body||active)return
  if(body.includes('VC1.'))return notify('配对码请粘贴到配对窗口')
  if(route==='plan'&&s.Mode==='off'){open('settings');notify('请先开启只读指挥，保存后再发送');return}
  if(route==='task'&&!paired){connect();return}
  act(async()=>{await rpc('send',{body,kind:route});type(prev=>prev.trim()===body?'':prev);changeView(false);setS(await rpc('state'));input.current?.focus()})
 }
 const done=new Set(events.filter(x=>['result','cancel','decline','error'].includes(x.kind)).map(x=>x.parent)),taken=new Set(events.filter(x=>x.kind==='start').map(x=>x.parent))
 const ongoing=events.filter(e=>e.kind==='task'&&!done.has(e.uid)).length
 const peerText=a?'Mac':'Windows'
 let date=''
 return <ConfigProvider theme={{algorithm:light?theme.defaultAlgorithm:theme.darkAlgorithm,token:{colorPrimary:light?'#395fd1':'#b9ceff',fontSize:14,fontFamily:'inherit'}}}>
 <div className={'desk '+(light?'light':'')}>
 {side&&<button className="scrim" aria-label="关闭侧栏" onClick={()=>toggle(false)}/>}
 <aside className={side?'open':''}>
  <div className="brand"><Mark/>VOID <span>Control</span></div>
  <div className="caption">工作区</div>
  <button className="nav" aria-pressed={!taskView} onClick={()=>changeView(false)}><MessagesSquare/>协作群聊</button>
  <button className="nav" aria-pressed={taskView} onClick={()=>changeView(true)}><ListChecks/>任务记录{ongoing>0&&<b>{ongoing}</b>}</button>
  <div className="caption">设备</div>
  <Node a me={a} status={a?modes[s.Mode]:peer} live={a?ok:live}/>
  <Node me={!a} status={a?peer:modes[s.Mode]} live={a?live:ok}/>
  <div className="grow"/>
  <button className="nav" onClick={()=>open('settings')}><SlidersHorizontal/>接单设置</button>
  <div className="profile"><span className="avatar"><UserRound/></span><div><strong>{a?'指挥端':'开发端'}</strong><small>{s.CLI}</small></div><button className="icon" aria-label="退出本机程序" title="退出本机程序" onClick={()=>open('quit')}><Power/></button></div>
 </aside>
 <main>
  <header><button className="icon hamburger" onClick={()=>toggle(true)} aria-label="展开侧栏"><PanelLeft/></button><h1>{taskView?'任务记录':'协作群聊'}</h1>
   <div className="status"><i className={ok?'lit':''}/>{ok?'中继在线':s.Status}</div>
   <div className="grow"/>
   {s.Mode!=='off'&&<button className="stop" disabled={active} onClick={()=>act(async()=>{await rpc('arm',{mode:'off'});notify('已请求停止接单')})}><CircleStop/>停止接单</button>}
   <button className="icon theme" title="切换外观" aria-label="切换外观" onClick={()=>{localStorage.vcLight=light?'no':'yes';flip(!light)}}>{light?<Moon/>:<Sun/>}</button>
   <button className="border" onClick={connect}><Cable/>{paired?'配对管理':'连接 '+peerText}</button>
  </header>
  {status&&<div className="warning">{status}</div>}
  <section className="stream" ref={scroll} onScroll={e=>{const m=e.currentTarget;stick.current=m.scrollHeight-m.scrollTop-m.clientHeight<80}}>
  {!entries.length?<section className="empty"><Diagram ready={ok} live={live}/>
   <h2>{taskView?'暂无任务':!paired?'连接你的 '+peerText:live?'设备已连接':'等待对端上线'}</h2>
   <p>{taskView?'收到任务后，派单、接单和验收记录会显示在这里。':!paired?(a?'在 Mac 打开 VOID Control，粘贴一次性配对码即可加入群聊。':'粘贴 Windows 指挥端生成的配对码，即可加入群聊。'):live?'发送第一条消息，普通聊天不会触发 Codex。':'对端上线后会补收这里的消息。'}</p>
   {!paired&&!taskView&&<button className="accent" disabled={active} onClick={connect}><Link2/>{a?'生成配对码':'输入配对码'}</button>}
   {taskView&&<button className="border" onClick={()=>changeView(false)}>回到群聊</button>}
  </section>:<div className="history">
  {entries.map(e=>{
   const when=new Date(e.created),next=when.toLocaleDateString('zh-CN'),sep=next!==date;date=next
   const human=e.kind==='chat'||e.kind==='plan'||e.kind==='task'&&!e.parent
   const mine=e.sender===s.Role&&human
   const author=human?(mine?'我':e.sender==='A'?'Windows 用户':'Mac 用户'):e.sender==='A'?'Codex · 总指挥':'Codex · 开发端'
   const action=(label,op)=><button className="border" disabled={active} onClick={()=>{if(op==='accept'&&s.Mode==='off'){open('settings');return}act(async()=>{await rpc(op,{parent:e.uid});notify('请求已提交')})}}>{label}</button>
   const ack=e.sender===s.Role?(!e.seq?'待发送':s.read>=e.seq?'已送达':'已发出'):''
   return <div className="item" key={e.uid}>{sep&&<div className="day">{date}</div>}
    <Bubble placement={mine?'end':'start'} variant="borderless"
     avatar={<span className={'avatar '+(human?'':e.sender==='A'?'sky':'lime')}>{human?<UserRound/>:e.sender==='A'?<Command/>:<Terminal/>}</span>}
     header={<div className="meta"><strong>{author}</strong>{e.kind!=='chat'&&<em>{types[e.kind]}</em>}<time>{when.toLocaleTimeString('zh-CN',{hour:'2-digit',minute:'2-digit',hour12:false})}</time></div>}
     styles={{content:{padding:0,background:'transparent',boxShadow:'none'},body:{maxWidth:'82%'}}}
     content={<div className={'message '+e.kind+(mine?' mine':'')}>{e.body}</div>}
     footer={<div className="receipt">{ack&&<span>{s.read>=e.seq&&e.seq>0?<CheckCheck/>:null}{ack}</span>}
      <button className="copy" title="复制消息" onClick={()=>act(async()=>{await navigator.clipboard.writeText(e.body);notify('已复制')})}><Copy/></button>
      {e.kind==='task'&&e.seq>0&&!done.has(e.uid)&&(a?action('取消任务','cancel'):!taken.has(e.uid)&&<>{action(s.Mode==='off'?'开启接单':'接单','accept')}{action('拒绝','decline')}</>)}</div>}/>
   </div>
  })}</div>}
  </section>
  <footer>
   {busy&&<p className="work"><Radio/>{[s.Busy,s.Queued?'排队 '+s.Queued+' 项':'',s.Pending?.length?'待送达 '+s.Pending.length+' 条':''].filter(Boolean).join(' · ')}</p>}
   <Sender ref={input} className="sender" value={msg} onChange={v=>type(v.slice(0,12000))} autoSize={{minRows:2,maxRows:7}} placeholder={routes.find(r=>r[0]===route)[3]} suffix={false} onSubmit={send}
    footer={<div className="line">
     {a?<div className="routes">{routes.map(([key,label,Icon])=><button key={key} aria-pressed={key===route} onClick={()=>{to(key);input.current?.focus()}}><Icon/>{label}</button>)}</div>:<span className="macnote"><MessagesSquare/>群聊</span>}
     <div className="grow"/><span className="shortcut">Shift + Enter 换行</span>
     <button className="send" aria-label="发送" disabled={active||!s.Ready||!msg.trim()} onClick={send}><ArrowUp size={20}/></button>
    </div>}/>
   <div className="foot"><span><Cloud/>{paired?(live?peerText+' 在线 · '+peer:peerText+' '+peer):'尚未配对'}</span><span>VOID Control　0.2</span></div>
  </footer>
 </main>
 {hint&&!page&&<div className="toast" role="status">{hint}</div>}
 <dialog ref={dia} onClose={()=>{show('');setCode('');note('')}}>
 <div className="line"><h2>{page==='settings'?'本机接单设置':page==='quit'?'退出 VOID Control':'连接 '+peerText}</h2><div className="grow"/><button className="icon" onClick={()=>show('')} aria-label="关闭"><X/></button></div>
 {page==='settings'?<>
  <div className="line login"><span>{s.CLI}</span><div className="grow"/><button disabled={active} className="border" onClick={()=>act(async()=>{await rpc('detect');setS(await rpc('state'))})}><RefreshCw/>检测</button></div>
  <label>本机项目目录<input value={dir} onChange={e=>folder(e.target.value)}/></label>
  <label>Codex 权限<select value={mode} onChange={e=>setMode(e.target.value)}><option value="off">仅聊天 · 关闭接单</option><option value="read">只读 · 分析与检查</option>{!a&&<option value="write">开发 · 项目内写入与测试</option>}</select></label>
  <p>{a?'启用只读后，「总指挥」可以回答问题、派单并审核回执。':'开启后，新任务会自动交给本机 Codex。之前收到的任务需手动接单。'}</p>
  <p>关窗后继续监听。退出后停止，重启默认仅聊天。</p>
  <div className="end"><button className="accent" disabled={active} onClick={()=>act(async()=>{if(mode==='write'&&!confirm('允许受信任的指挥端在所选项目内自动修改文件和测试？'))return;await rpc('arm',{folder:dir.trim(),mode});show('')})}>保存设置</button></div>
 </>:page==='quit'?<><p>退出后会停止监听并取消本机正在执行的工作。</p><div className="end"><button className="border" onClick={()=>show('')}>取消</button><button className="stop" onClick={()=>act(async()=>{await rpc('quit');close(true);window.close()})}>退出程序</button></div></>:page==='pair'?<>
  <p>{a?'仅通过私密渠道把配对码发送给自己的 Mac。配对成功后，原开发端会被替换。':'请粘贴 Windows 指挥端生成的完整配对码。首次连接默认只聊天。'}</p>
  <textarea readOnly={a} autoComplete="off" rows={4} spellCheck={false} value={code} onChange={e=>setCode(e.target.value)} onFocus={e=>a&&e.target.select()} placeholder={a?(active?'正在生成…':'点击生成配对码'):'VC1.…'}/>
  <p>仅能使用一次，15 分钟有效。请勿分享至群聊或公开页面。</p>
  <div className="end">
  {a&&paired&&<button className="stop" disabled={active} onClick={()=>act(async()=>{if(confirm('确认解除配对？请先在 Mac 上停止任务。')){await rpc('revoke');show('')}})}>解除配对</button>}
  {a&&<button disabled={active} className={code?'border':'accent'} onClick={()=>act(invite)}>{code?'重新生成':'生成配对码'}</button>}
  {a&&code&&<button className="accent" onClick={()=>act(async()=>{await navigator.clipboard.writeText(code);notify('已复制，粘贴至 Mac 配对窗口。')})}><Copy/>复制配对码</button>}
  {!a&&<button className="accent" disabled={!code.trim()||active} onClick={()=>act(async()=>{await rpc('join',{body:code.trim()});show('')})}>连接</button>}
  </div>
 </>:null}
 {page&&hint&&<div className="inlineNote">{hint}</div>}
 </dialog></div></ConfigProvider>
}
createRoot(document.getElementById('root')).render(<Desk/>)
