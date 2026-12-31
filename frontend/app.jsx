import {useLayoutEffect,useEffect,useState,useRef,useMemo} from 'react'
import {createRoot} from 'react-dom/client'
import {Bubble,Sender} from '@ant-design/x'
import {ConfigProvider,theme} from 'antd'
import {MessagesSquare,ListChecks,Laptop,Monitor,SlidersHorizontal,Power,ArrowUp,ArrowUpRight,Link2,UserRound,X,CircleStop,Copy,Terminal,PanelLeft,RefreshCw,CheckCheck,Cloud,Orbit as Twin,ChevronRight} from 'lucide-react'
import {Orbit} from './orbit'
import {Capsule,IslandHeader,PrivateChat,useIsland,native} from './island'
import {CircleDot,MessageCircle} from 'lucide-react'
import {timeline,FeedbackCard} from './feedback'
import {useReadingPosition,ProjectPreview} from './history'
import {Notice,useNotice} from './notice'
const modes={off:'仅聊天',read:'只读',write:'项目内开发'}
const types={chat:'群聊',plan:'双 AI 协作',task:'协作请求',start:'开始处理',result:'回复',error:'处理失败',review:'协作总结',advice:'回复',cancel:'请求取消',decline:'已拒绝'}
function routesFor(peer){
 return [['chat','群聊',MessagesSquare,'输入消息，和对方聊聊…'],['plan','双 AI 协作',Twin,'一起讨论或完成任务，双方 Codex 会依次参与…'],['task',peer+' Codex',Terminal,'直接发给 '+peer+' 上的 Codex…']]
}
async function rpc(op,params={}){
 const r=await fetch('/local',{method:'POST',headers:{'X-Void-Control':'1','Content-Type':'application/json'},body:JSON.stringify({op,...params})})
 if(!r.ok)throw Error('本机客户端无法访问')
 const x=await r.json();if(x.error)throw Error(x.error);return x
}
function Mark(){return <svg viewBox="0 0 42 36" width="31" height="29" aria-hidden="true"><path fill="currentColor" d="M0 3h9l12 20 12-20h9L21 36Z"/><path fill="var(--mint)" d="M14 3h14l-7 12Z"/></svg>}
function Node({a,me,status,live}){
 const Icon=a?Monitor:Laptop
 return <div className="node"><div className={'avatar '+(a?'sky':'lime')}><Icon size={19}/><i className={live?'lit':''}/></div><div><strong>{a?'Windows':'Mac'}</strong>{me&&<span className="tag">本机</span>}<small>{status}</small></div></div>
}
function Wave(){
 return <span className="wave" aria-hidden="true">{[0,1,2,3,4].map(i=><b key={i} style={{animationDelay:(-i*.17)+'s'}}/>)}</span>
}
function Choice({items,chosen,select}){
 const tray=useRef(null), highlight=useRef(null)
 useLayoutEffect(()=>{
  const target=tray.current.querySelector('[aria-pressed=true]')
  function fit(){
   const el=highlight.current
   if(!el||!target)return
   const bounds=target.getBoundingClientRect()
   const left=bounds.left-tray.current.getBoundingClientRect().left
   el.style.transform='translateX('+left+'px) scaleX('+bounds.width/100+')'
  }
  const ro=new ResizeObserver(fit)
  ro.observe(tray.current)
  fit()
  return ()=>ro.disconnect()
 },[chosen])
 return <div className="routes" ref={tray}><div className="glider" ref={highlight}/>
  {items.map(([key,label,Icon])=><button key={key} aria-pressed={key===chosen} onClick={()=>select(key)}><Icon/>{label}</button>)}
 </div>
}
function Desk(){
 const [s,setS]=useState(null),[problem,setProblem]=useState(''),[tasksOpen,view]=useState(false),[msg,type]=useState(''),[route,to]=useState('chat'),[active,lock]=useState(false),[side,toggle]=useState(false),[page,show]=useState(''),[code,setCode]=useState(''),[dir,folder]=useState(''),[mode,setMode]=useState('off'),[hint,note]=useState(''),[light,flip]=useState(localStorage.vcLight!=='no'),[closed,close]=useState(false)
 const [privateText,writePrivate]=useState(''),[peek,setPeek]=useState({}),[confirming,confirmAction]=useState('')
 const [channel,setChannel]=useState(localStorage.vcChannel||''),[preview,showPreview]=useState(null)
 const [jump,goIssue]=useState(null),lastFeedback=useRef(null)
 const hasDraft=!!(msg||privateText)
 const ui=useIsland(page,rpc)
 const compact=ui.screen==='chat'
 const taskView=!compact&&tasksOpen
 const palette=ui.screen==='panel'&&light
 const isPrivate=!taskView&&(channel?channel==='private':!s?.paired)
 const visible=!ui.folding&&ui.screen!=='mini'
 useLayoutEffect(()=>{document.documentElement.dataset.tone=palette?'light':'dark'},[palette])
 const dia=useRef(null),timer=useRef(),input=useRef(null),last=useRef('')
 function notify(text){clearTimeout(timer.current);note(text);timer.current=setTimeout(()=>note(''),4200)}
 async function act(f){if(active)return;lock(true);try{await f();setS(await rpc('state'))}catch(e){notify(e.message)}finally{lock(false)}}
 useEffect(()=>{
  let gone=false,t
  const mini=ui.screen==='mini'
  last.current=''
  async function load(){
   try{
    const data=await rpc(mini?'peek':'state')
    if(gone)return
    if(mini&&data.Expand){ui.change('chat');return}
    const key=JSON.stringify(data)
    if(last.current!==key){last.current=key;mini?setPeek(data):setS(data)}
    setProblem('')
   }catch{if(!gone){setProblem('本机服务已停止，请重新打开 VOID Control。');setPeek({})}}
   if(!gone)t=setTimeout(load,mini?950:ui.screen==='chat'?550:700)
  }
  load()
  return()=>{gone=true;clearTimeout(t)}
 },[ui.screen])
 useEffect(()=>{if(page&&dia.current&&!dia.current.open)dia.current.showModal();if(!page&&dia.current?.open)dia.current.close()},[page])
 const events=useMemo(()=>timeline(s),[s])
 const entries=taskView?events.filter(e=>['task','start','result','error','cancel','decline','review'].includes(e.kind)):events
 const recent=entries.at(-1)
 const {scroll,track,toBottom,atEnd}=useReadingPosition(visible&&!isPrivate,taskView?'tasks':'group',ui.screen,recent?.uid)
 const packet=ui.screen==='mini'?peek:s
 const [notice,hideNotice]=useNotice(rpc,ui.screen,packet,visible&&!page&&!side&&!taskView&&!isPrivate&&atEnd)
 useEffect(()=>{
  if(!jump||!visible||isPrivate||taskView||!s?.Issues?.length)return
  const ev=s.events?.find(e=>e.seq===jump.seq)
  const id=jump.id||(ev?.kind==='issue_state'?ev.parent:ev?.kind==='issue'?ev.uid:null)
  if(jump.seq&&!id&&s.Through<jump.seq)return
  const latest=[...s.Issues].sort((a,b)=>b.Updated-a.Updated)[0].ID
  const card=Array.from(scroll.current?.querySelectorAll('[data-feedback]')||[]).find(el=>el.dataset.feedback===(id||latest))
  if(!card)return
  const timer=setTimeout(()=>{
   card.scrollIntoView({block:'center',behavior:matchMedia('(prefers-reduced-motion: reduce)').matches?'instant':'smooth'})
   lastFeedback.current=card.dataset.feedback
   card.focus({preventScroll:true})
   if(s.NewIssues)rpc('read',{mode:'issues',through:s.Through}).catch(()=>{})
   goIssue(null)
  },120)
  return ()=>clearTimeout(timer)
 },[jump,visible,isPrivate,taskView,s?.Through,s?.Issues?.length])
 const surface=ui.folding?'mini':ui.screen==='mini'&&notice?'alert':ui.screen
 useLayoutEffect(()=>{
  if(!native)return
  document.documentElement.dataset.surface=surface
  const reduced=matchMedia('(prefers-reduced-motion: reduce)').matches
  rpc('layout',{mode:surface,kind:reduced?'instant':'motion'}).catch(e=>notify(e.message))
 },[surface])
 const safeToRestart=!hasDraft&&!s?.Busy&&!s?.Queued&&!s?.Chat?.Working&&!s?.Project?.Working&&!s?.Pending?.length&&!(s?.online&&s?.peerBusy)
 const shouldInstall=ui.screen==='mini'&&!notice&&!peek.Working&&peek.CanUpdate&&peek.Update?.Ready&&!peek.Update?.Disabled&&!peek.Update?.Installing&&!hasDraft&&!page&&!active
 useEffect(()=>{
  if(!shouldInstall)return
  const timeout=setTimeout(()=>{rpc('installUpdate').catch(()=>{})},30000)
  return ()=>clearTimeout(timeout)
 },[shouldInstall,peek.Update?.Available])
 const foldingCap=ui.folding?<div className="closingCap" aria-hidden="true"><Capsule info={peek} ui={ui}/></div>:null
 const banner=notice&&packet?<Notice event={notice} info={packet} compact={ui.screen==='mini'} open={dest=>{hideNotice();panel('group');if(dest==='issues')goIssue({seq:notice.Seq})}}/>:null
 if(closed)return <div className="waiting">已退出 VOID Control，可以关闭此窗口。</div>
 if(ui.screen==='mini')return banner||<Capsule ui={ui} info={peek}/>
 if(!s)return <div className="waiting">{problem}</div>
 const a=s.Role==='A',ok=s.Connected&&!problem,paired=s.paired,live=ok&&paired&&s.online,peer=!paired?'未配对':!ok?'未知':!live?'离线':modes[s.peerMode]||'在线'
 const busy=!!s.Busy||s.Queued>0||!!s.Pending?.length
 const peerText=a?'Mac':'Windows',home=a?'Windows':'Mac',routes=routesFor(peerText)
 const status=problem||s.Fault||s.Problem
 function choose(which){
  view(which==='tasks');toggle(false);goIssue(null)
  if(which==='group'||which==='private'){
   localStorage.vcChannel=which
   setChannel(which)
  }
 }
 function panel(which){choose(which);ui.change('panel');if(which==='pair')connect()}
 const cards=[...(s.Issues||[])].sort((a,b)=>b.Updated-a.Updated)
 const jumpFeedback=()=>{
  const selected=s.NewIssues?null:lastFeedback.current
  const i=cards.findIndex(c=>c.ID===selected)
  if(isPrivate||taskView)choose('group')
  goIssue({id:cards[(i+1)%cards.length]?.ID})
 }
 function open(which){if(compact)ui.change('panel');toggle(false);confirmAction('');note('');folder(s.Folder);setMode(s.Mode);setCode('');show(which)}
 function changeView(v){choose(v?'tasks':'group')}
 async function invite(){setCode('');const data=await rpc('invite');setCode(data.code)}
 function connect(){open('pair');if(a&&!paired)act(invite)}
 function send(){
  const body=msg.trim();if(!body||active)return
  if(body.includes('VC1.'))return notify('配对码请粘贴到配对窗口')
  if(!paired){connect();return}
  if(route==='plan'&&s.Mode==='off'){open('settings');notify('请先选择本机 Codex 权限，保存后再发送');return}
  act(async()=>{await rpc('send',{body,kind:route});type(prev=>prev.trim()===body?'':prev);toBottom();changeView(false);input.current?.focus()})
 }
 const done=new Set(events.filter(x=>['result','cancel','decline','error'].includes(x.kind)).map(x=>x.parent)),taken=new Set(events.filter(x=>x.kind==='start').map(x=>x.parent))
 const ongoing=events.filter(e=>e.kind==='task'&&!done.has(e.uid)).length
 const previewProject=()=>act(async()=>{const p=await rpc('projectPreview');showPreview(p);open('project')})
 const project=s.Project||{}
 const links=<>{cards.length>0&&<button aria-label="定位聊天中的反馈" title="查看最近的反馈" className="jumpIssue" onClick={jumpFeedback}><CircleDot/>{s.NewIssues>0?<b className="unread">{s.NewIssues}</b>:<span>{cards.length}</span>}</button>}
  {!isPrivate&&!taskView&&(project.Thread||entries.length>0&&paired)&&<button className="openProject" disabled={active||(!project.Thread&&project.Working)} onClick={()=>project.Thread?act(()=>rpc('openProject')):previewProject()} title="打开本机 Codex 项目会话">{project.Working&&<i className="lit"/>}{project.Thread?'打开 Codex':project.Working?'同步中…':'连接 Codex'}<ArrowUpRight/></button>}</>
 const partnerWorking=live&&s.peerBusy
 const moving=busy||partnerWorking
 let date=''
 const content=isPrivate?<PrivateChat {...{s,rpc,act,active,problem}} hint={compact?hint:null} light={palette} text={privateText} setText={writePrivate} openPanel={panel}/>:<>
  <section className="stream" ref={scroll} onScroll={track} aria-label="项目聊天记录">
  {!entries.length?<section className="empty">
   <Orbit live={live} light={palette} paused={!!page||!!side}/>
   <div className="intro" key={taskView?'tasks':live?'live':paired?'paired':'idle'}>
   <h2>{taskView?'暂无任务':!paired?'连接你的 '+peerText:live?'设备已连接':'等待对端上线'}</h2>
   <p>{taskView?'双方的协作请求、处理进展和回复会显示在这里。':!paired?(a?'在 Mac 打开 VOID Control，输入配对码即可加入。':'输入 Windows 上生成的配对码即可加入。'):live?'发送消息，或切换到「双 AI 协作」让两个 Codex 一起工作。':'对端上线后会补收这里的消息。'}</p>
   {!paired&&!taskView&&<button className="accent" disabled={active} onClick={connect}><Link2/>{a?'生成配对码':'输入配对码'}</button>}
   {taskView&&<button className="border" onClick={()=>changeView(false)}>回到群聊<ChevronRight/></button>}
   {!compact&&paired&&live&&!taskView&&s.Mode==='off'&&<button className="accent" onClick={()=>open('settings')}>启用本机 Codex <ArrowUpRight/></button>}
   </div>
  </section>:<div className="history">
  {entries.map(e=>{
   const when=new Date(e.created),next=when.toLocaleDateString('zh-CN'),sep=next!==date;date=next
   if(e.issue)return <div className="item feedbackRow" key={e.uid} data-message={e.uid}>{sep&&<div className="day">{date}</div>}
    <FeedbackCard issue={e.issue} source={e.source} me={s.Role} paired={paired} active={active} onChange={(parent,mode)=>act(()=>rpc('issueState',{parent,mode}))}/>
   </div>
   const human=e.kind==='chat'||e.kind==='plan'||e.kind==='task'&&!e.parent
   const mine=e.sender===s.Role&&human
   const author=human?(mine?'我':e.sender==='A'?'Windows 用户':'Mac 用户'):e.sender==='A'?'Windows · Codex':'Mac · Codex'
   const action=(label,op)=><button className="border" disabled={active} onClick={()=>{if(op==='accept'&&s.Mode==='off'){open('settings');return}act(async()=>{await rpc(op,{parent:e.uid});notify('请求已提交')})}}>{label}</button>
   const ack=e.sender===s.Role?(!e.seq?'待发送':s.read>=e.seq?'已送达':'已发出'):''
   return <div className={'item'+(recent.uid===e.uid?' newest':'')+(mine?' own':'')} key={e.uid} data-message={e.uid}>{sep&&<div className="day">{date}</div>}
    <Bubble placement={mine?'end':'start'} variant="borderless"
     avatar={<span className={'avatar '+(human?'':e.sender==='A'?'sky':'lime')}>{human?<UserRound/>:e.sender==='A'?<Monitor/>:<Terminal/>}</span>}
     header={<div className="meta"><strong>{author}</strong>{e.kind!=='chat'&&<em>{types[e.kind]}</em>}<time>{when.toLocaleTimeString('zh-CN',{hour:'2-digit',minute:'2-digit',hour12:false})}</time></div>}
     styles={{content:{padding:0,background:'transparent',boxShadow:'none'},body:{maxWidth:'82%'}}}
     content={<div className={'message '+e.kind+(mine?' mine':'')}>{e.body}</div>}
     footer={<div className="receipt">{ack&&<span>{s.read>=e.seq&&e.seq>0?<CheckCheck/>:null}{ack}</span>}
      <button className="copy" title="复制消息" onClick={()=>act(async()=>{await navigator.clipboard.writeText(e.body);notify('已复制')})}><Copy/></button>
      {!compact&&e.LocalThread&&<button className="taskLink" onClick={()=>act(()=>rpc('openTask',{parent:e.uid}))}>在 Codex 查看任务<ArrowUpRight/></button>}
      {e.kind==='task'&&e.seq>0&&!done.has(e.uid)&&(e.sender===s.Role?action('取消任务','cancel'):!taken.has(e.uid)&&<>{action(s.Mode==='off'?'协作设置':'接受','accept')}{action('拒绝','decline')}</>)}</div>}/>
   </div>
  })}</div>}
  </section>
  <footer className={moving?'active':''}>
   {moving&&<p className="work" role="status"><Wave/>{[s.Busy,partnerWorking?peerText+' 已开始处理':'',s.Queued?'排队 '+s.Queued+' 项':'',s.Pending?.length?'待送达 '+s.Pending.length+' 条':''].filter(Boolean).join(' · ')}</p>}
   <Sender ref={input} className="sender" value={msg} onChange={v=>type(v.slice(0,12000))} autoSize={{minRows:compact?1:2,maxRows:compact?3:7}} placeholder={routes.find(r=>r[0]===route)[3]} suffix={false} onSubmit={send}
    footer={<div className="line">
     <Choice items={routes} chosen={route} select={key=>{to(key);input.current?.focus()}}/>
     <div className="grow"/>{!compact&&<span className="shortcut">Shift + Enter 换行</span>}
     <button className="send" aria-label="发送" disabled={active||!msg.trim()} onClick={send}><ArrowUp size={20}/></button>
    </div>}/>
   {!compact&&<div className="foot"><span><Cloud/>{!paired?'尚未配对':route!=='chat'&&peer==='仅聊天'?peerText+' 需手动接受任务':live?peerText+' 在线 · '+peer:peerText+' '+peer}</span>{!taskView&&project.Thread&&(project.Working?<span>正在写入 Codex…</span>:project.Auto?<span>{project.Waiting?'等待自动同步':'Codex 自动同步已开启'}</span>:project.Waiting?<button className="projectLink" disabled={active} onClick={previewProject}>同步新消息</button>:<span>已连接 Codex</span>)}</div>}
   {s.Project?.Error&&<div className="quickError" role="alert">{s.Project.Error}</div>}
  </footer></>
 return <ConfigProvider theme={{algorithm:palette?theme.defaultAlgorithm:theme.darkAlgorithm,token:{colorPrimary:palette?'#395fd1':'#b9ceff',fontSize:14,fontFamily:'inherit'}}}>
 {foldingCap}
 {compact?<section className="quick">
  <IslandHeader {...{s,isPrivate,links}} select={choose} openPanel={panel}/>
  {!isPrivate&&(status||hint)&&<div className="quickError" role="alert">{hint||status}</div>}
  {content}
  {banner}
 </section>:<div className={'desk '+(light?'light ':'')+(native?'islandPanel':'')}>
 {side&&<button className="scrim" aria-label="关闭侧栏" onClick={()=>toggle(false)}/>}
 <aside className={side?'open':''}>
  <div className="brand"><Mark/>VOID <span>Control</span></div>
  <div className="caption">工作区</div>
  <button className="nav" aria-pressed={!taskView&&!isPrivate} onClick={()=>changeView(false)}><MessagesSquare/>项目聊天{s.NewChat>0&&<b className="unread">{s.NewChat}</b>}</button>
  <button className="nav" aria-pressed={isPrivate} onClick={()=>choose('private')}><MessageCircle/>本机私聊</button>
  <button className="nav" aria-pressed={taskView} onClick={()=>changeView(true)}><ListChecks/>任务记录{ongoing>0&&<b>{ongoing}</b>}</button>
  <div className="caption">设备</div>
  <Node a me={a} status={a?modes[s.Mode]:peer} live={a?ok:live}/>
  <Node me={!a} status={a?peer:modes[s.Mode]} live={a?live:ok}/>
  <div className="grow"/>
  <button className="nav" onClick={()=>open('settings')}><SlidersHorizontal/>协作设置{s.Update?.Ready&&<b>可升级</b>}</button>
  <div className="profile"><span className="avatar"><UserRound/></span><div><strong>本机 Codex</strong><small>{s.CLI}</small></div><button className="icon" aria-label="退出本机程序" title="退出本机程序" onClick={()=>open('quit')}><Power/></button></div>
 </aside>
 <main>
  <header><button className="icon hamburger" onClick={()=>toggle(true)} aria-label="展开侧栏"><PanelLeft/></button><h1 key={channel+taskView}>{isPrivate?'本机私聊':taskView?'任务记录':'项目聊天'}</h1>
   <div className="status" role="status">{moving&&ok?<Wave/>:<i className={ok?'lit':''}/>}{problem?'本机离线':ok?(live?'双端在线':'中继在线'):s.Status}</div>
   <div className="grow"/>
   {!isPrivate&&entries.length>0&&<div className={'transfer'+(moving?' flowing':'')} aria-hidden="true"><Monitor/><span key={recent?.uid} className={recent?.sender==='A'?'east':'west'}><b/></span><Laptop/></div>}
   {links}
   {s.Mode!=='off'&&<button className="stop" disabled={active} onClick={()=>act(async()=>{await rpc('arm',{mode:'off'});notify('已请求停止协作')})}><CircleStop/>停止协作</button>}
   {native&&<button className="chatNav" onClick={()=>{if(taskView)choose('group');ui.change('chat')}} aria-label="返回灵动岛">灵动岛</button>}
   {!isPrivate&&!paired&&entries.length>0&&<button className="border" onClick={connect}><Link2/>连接 {peerText}</button>}
  </header>
  {status&&<div className="warning">{status}</div>}
  {content}
 </main>
 {!page&&banner}
 {hint&&!page&&<div className="toast" role="status">{hint}</div>}
 <dialog ref={dia} onClose={()=>{show('');setCode('');note('');showPreview(null)}}>
 <div className="line"><h2>{page==='project'?'在本机 Codex 中继续':page==='settings'?'本机协作设置':page==='quit'?'退出 VOID Control':'连接 '+peerText}</h2><div className="grow"/><button className="icon" onClick={()=>show('')} aria-label="关闭"><X/></button></div>
 {page==='project'&&preview?<ProjectPreview {...{preview,active}} confirm={mode=>act(async()=>{
  await rpc('projectContinue',{mode,folder:preview.Folder,through:preview.Through,body:preview.Text})
  show('');showPreview(null);notify('正在整理项目聊天，完成后打开本机 Codex')
 })} settings={()=>open('settings')}/>:page==='settings'?<>
  <div className="prefRow">
   <label><input type="checkbox" checked={!light} onChange={()=>{localStorage.vcLight=light?'no':'yes';flip(!light)}}/>协作区深色外观</label>
   <label><input type="checkbox" checked={!s.Muted} disabled={active} onChange={()=>act(async()=>{await rpc('mute',{mode:s.Muted?'off':'on'});setS(await rpc('state'))})}/>消息提示音</label>
  </div>
  {s.Update&&<div className="versionRow">
   <div className="line"><strong>VOID Control {s.Update.Current}</strong><span className="grow"/>
    <label><input type="checkbox" checked={!s.Update.Disabled} disabled={active||s.Update.Installing} onChange={e=>act(()=>rpc('autoUpdate',{mode:e.target.checked?'on':'off'}))}/>空闲自动升级</label>
   </div>
   <div className="line"><small role="status">{s.Update.Installing?'正在升级，请稍等':s.Update.Ready?(safeToRestart?'已验证 '+s.Update.Available+'，将保留当前设置':'请先发送或清空草稿，并等待任务完成'):s.Update.Message||(s.Update.Disabled?'已暂停自动检查':'启动时和每 10 分钟检查 GitHub')}</small><span className="grow"/>
    {s.Update.Ready?<button className="border" disabled={active||s.Update.Installing||!safeToRestart} onClick={()=>act(async()=>{await rpc('installUpdate',{mode:'manual'});notify('已开始升级，配对会保留')})}>安装并重启</button>
    :<button className="border" disabled={active||s.Update.Checking} onClick={()=>act(()=>rpc('checkUpdate'))}>{s.Update.Checking?'检查中…':'检查更新'}</button>}
   </div>
  </div>}
  <div className="line login"><span>{s.CLI}</span><div className="grow"/><button disabled={active} className="border" onClick={()=>act(async()=>{await rpc('detect');setS(await rpc('state'))})}><RefreshCw/>检测</button></div>
  <div className="prefRow syncPref">
   <label><input type="checkbox" checked={!!project.Auto} disabled={!project.Thread||active||project.Working} onChange={e=>act(()=>rpc('autoProject',{mode:e.target.checked?'on':'off',folder:s.Folder}))}/>自动同步到 Codex</label>
   <label><input type="checkbox" checked={!!s.Chat?.AutoFeedback} disabled={active} onChange={e=>act(()=>rpc('autoFeedback',{mode:e.target.checked?'on':'off'}))}/>AI 反馈卡片</label>
   <small>{project.Thread?'每批新增项目消息会调用一次本机模型。':'先在项目聊天里点击「连接 Codex」。'}聊天原文只在项目内同步。私聊只分享问题摘要。</small>
  </div>
  <div className="manageRow">
    <button onClick={connect}><Link2/>{paired?'配对管理':'连接 '+peerText}</button>
    {s.Chat?.Thread&&<button onClick={()=>act(async()=>{await navigator.clipboard.writeText('codex resume '+s.Chat.Thread);notify('已复制续聊命令')})}><Copy/>复制终端续聊命令</button>}
  </div>
  <label>固定项目目录<input value={dir} onChange={e=>{folder(e.target.value);confirmAction('')}}/></label>
  <p>项目续聊和协作任务按此目录归档。两台设备可使用各自的本地路径。私聊独立保存。</p>
  <label>Codex 权限<select value={mode} onChange={e=>{setMode(e.target.value);confirmAction('')}}><option value="off">仅聊天 · 暂停协作</option><option value="read">只读 · 分析与检查</option><option value="write">开发 · 项目内写入与测试</option></select></label>
  <p>启用后，本机 Codex 会自动处理新请求并保留任务会话。旧请求需手动接受。</p>
  <p>默认允许修改当前项目，重启后保留本机选择。普通聊天和反馈不会执行文件操作。</p>
  <div className="end"><button className="accent" disabled={active} onClick={()=>act(async()=>{await rpc('arm',{folder:dir.trim(),mode});setS(await rpc('state'));show('')})}>保存设置</button></div>
 </>:page==='quit'?<><p>退出后会停止监听并取消本机正在执行的工作。</p><div className="end"><button className="border" onClick={()=>show('')}>取消</button><button className="stop" onClick={()=>act(async()=>{await rpc('quit');close(true);window.close()})}>退出程序</button></div></>:page==='pair'?<>
  {paired&&(ok||a)?<>
   <p>这台 {home} 已和 {peerText} 配对。两端都能发起协作，各自管理本机的权限。</p>
   <div className="end"><button className="stop" disabled={active} onClick={()=>act(async()=>{if(confirming!=='unlink'){confirmAction('unlink');notify('请先在两台电脑上停止协作。再次点击将解除连接。');return}{await rpc('revoke');setS(await rpc('state'));show('')}})}>{confirming==='unlink'?'确认解除配对':'解除配对'}</button></div>
  </>:<>
  <p>{a?'将一次性配对码私下传到你的 Mac，在配对窗口输入。':'请粘贴 Windows 生成的完整配对码。新协作请求默认可修改本机选定项目，可在设置中暂停。'}</p>
  <textarea readOnly={a} autoComplete="off" rows={4} spellCheck={false} value={code} onChange={e=>setCode(e.target.value)} onFocus={e=>a&&e.target.select()} placeholder={a?(active?'正在生成…':'点击生成配对码'):'VC1.…'}/>
  <p>仅能使用一次，15 分钟有效。请勿分享至群聊或公开页面。</p>
  <div className="end">
  {a&&<button disabled={active} className={code?'border':'accent'} onClick={()=>act(invite)}>{code?'重新生成':'生成配对码'}</button>}
  {a&&code&&<button className="accent" onClick={()=>act(async()=>{await navigator.clipboard.writeText(code);notify('已复制，粘贴至 Mac 配对窗口。')})}><Copy/>复制配对码</button>}
  {!a&&<button className="accent" disabled={!code.trim()||active} onClick={()=>act(async()=>{await rpc('join',{body:code.trim()});setS(await rpc('state'));show('')})}>连接</button>}
  </div>
  </>}
 </>:null}
 {page&&hint&&<div className="inlineNote">{hint}</div>}
 </dialog></div>}</ConfigProvider>
}
createRoot(document.getElementById('root')).render(<Desk/>)
