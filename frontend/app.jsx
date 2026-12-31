import {useLayoutEffect,useEffect,useState,useRef,useMemo} from 'react'
import {createRoot} from 'react-dom/client'
import {Bubble,Sender} from '@ant-design/x'
import {ConfigProvider,theme} from 'antd'
import {MessagesSquare,ListChecks,Laptop,Monitor,SlidersHorizontal,Power,ArrowUp,ArrowUpRight,Link2,UserRound,X,CircleStop,Copy,Terminal,PanelLeft,RefreshCw,CheckCheck,Cloud,Orbit as Twin,ChevronRight} from 'lucide-react'
import {Orbit} from './orbit'
import {Capsule,PrivateChat,Issues,useIsland,native} from './island'
import {CircleDot,MessageCircle} from 'lucide-react'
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
 const [s,setS]=useState(null),[problem,setProblem]=useState(''),[taskView,view]=useState(false),[msg,type]=useState(''),[route,to]=useState('chat'),[active,lock]=useState(false),[side,toggle]=useState(false),[page,show]=useState(''),[code,setCode]=useState(''),[dir,folder]=useState(''),[mode,setMode]=useState('off'),[hint,note]=useState(''),[light,flip]=useState(localStorage.vcLight!=='no'),[closed,close]=useState(false)
 const [issues,tickets]=useState(false),[privateText,writePrivate]=useState(''),[peek,setPeek]=useState({}),[confirming,confirmAction]=useState('')
 const ui=useIsland(page)
 useLayoutEffect(()=>{document.documentElement.dataset.tone=light?'light':'dark'},[light])
 const scroll=useRef(null),stick=useRef(true),dia=useRef(null),timer=useRef(),input=useRef(null),last=useRef('')
 function notify(text){clearTimeout(timer.current);note(text);timer.current=setTimeout(()=>note(''),4200)}
 async function act(f){if(active)return;lock(true);try{await f();if(ui.screen==='chat'||issues)setS(await rpc('state'))}catch(e){notify(e.message)}finally{lock(false)}}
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
 const events=useMemo(()=>[...(s?.events||[]),...(s?.Pending||[])].filter(e=>!e.kind.startsWith('issue')),[s])
 const entries=taskView?events.filter(e=>['task','start','result','error','cancel','decline','review'].includes(e.kind)):events
 const recent=entries.at(-1)
 useEffect(()=>{if(scroll.current&&stick.current&&!issues)scroll.current.scrollTop=scroll.current.scrollHeight},[recent?.uid,taskView,issues,ui.screen])
 const packet=ui.screen==='mini'?peek:s
 const [notice,hideNotice]=useNotice(rpc,ui.screen,packet,issues?'issues':'group',!page&&(!taskView||issues))
 const surface=ui.folding?'mini':ui.screen==='mini'&&notice?'alert':ui.screen
 useLayoutEffect(()=>{
  if(!native)return
  document.documentElement.dataset.surface=surface
  const reduced=matchMedia('(prefers-reduced-motion: reduce)').matches
  rpc('layout',{mode:surface,kind:reduced?'instant':'motion'}).catch(e=>notify(e.message))
 },[surface])
 const foldingCap=ui.folding?<div className="closingCap" aria-hidden="true"><Capsule info={peek} ui={ui}/></div>:null
 const banner=notice&&packet?<Notice event={notice} info={packet} compact={ui.screen==='mini'} open={dest=>{hideNotice();panel(dest)}}/>:null
 if(closed)return <div className="waiting">已退出 VOID Control，可以关闭此窗口。</div>
 if(ui.screen==='mini')return banner||<Capsule ui={ui} info={peek}/>
 if(!s)return <div className="waiting">{problem}</div>
 const a=s.Role==='A',ok=s.Connected&&!problem,paired=s.paired,live=ok&&paired&&s.online,peer=!paired?'未配对':!ok?'未知':!live?'离线':modes[s.peerMode]||'在线'
 const busy=!!s.Busy||s.Queued>0||!!s.Pending?.length
 const peerText=a?'Mac':'Windows',home=a?'Windows':'Mac',routes=routesFor(peerText)
 const status=problem||s.Fault||s.Problem
 function panel(which){changeView(false);tickets(which==='issues');ui.change('panel');if(which==='pair')open('pair')}
 if(ui.screen==='chat')return <>{foldingCap}{banner}<PrivateChat {...{s,light,rpc,act,active,hint,problem}} text={privateText} setText={writePrivate} openPanel={panel}/></>
 const issueCount=(s.Issues||[]).filter(it=>it.Status!=='done').length
 function open(which){toggle(false);confirmAction('');note('');folder(s.Folder);setMode(s.Mode);setCode('');show(which)}
 function changeView(v){tickets(false);view(v);toggle(false);stick.current=true}
 async function invite(){setCode('');const data=await rpc('invite');setCode(data.code)}
 function connect(){open('pair');if(a&&!paired)act(invite)}
 function send(){
  const body=msg.trim();if(!body||active)return
  if(body.includes('VC1.'))return notify('配对码请粘贴到配对窗口')
  if(!paired){connect();return}
  if(route==='plan'&&s.Mode==='off'){open('settings');notify('请先选择本机 Codex 权限，保存后再发送');return}
  act(async()=>{await rpc('send',{body,kind:route});type(prev=>prev.trim()===body?'':prev);changeView(false);setS(await rpc('state'));input.current?.focus()})
 }
 const done=new Set(events.filter(x=>['result','cancel','decline','error'].includes(x.kind)).map(x=>x.parent)),taken=new Set(events.filter(x=>x.kind==='start').map(x=>x.parent))
 const ongoing=events.filter(e=>e.kind==='task'&&!done.has(e.uid)).length
 const partnerWorking=live&&s.peerBusy
 const moving=busy||partnerWorking
 let date=''
 return <ConfigProvider theme={{algorithm:light?theme.defaultAlgorithm:theme.darkAlgorithm,token:{colorPrimary:light?'#395fd1':'#b9ceff',fontSize:14,fontFamily:'inherit'}}}>
 {foldingCap}
 <div className={'desk '+(light?'light ':'')+(native?'islandPanel':'')}>
 {side&&<button className="scrim" aria-label="关闭侧栏" onClick={()=>toggle(false)}/>}
 <aside className={side?'open':''}>
  <div className="brand"><Mark/>VOID <span>Control</span></div>
  <div className="caption">工作区</div>
  <button className="nav" aria-pressed={!taskView&&!issues} onClick={()=>changeView(false)}><MessagesSquare/>协作群聊{s.NewChat>0&&<b className="unread">{s.NewChat}</b>}</button>
  <button className="nav" aria-pressed={taskView&&!issues} onClick={()=>changeView(true)}><ListChecks/>任务记录{ongoing>0&&<b>{ongoing}</b>}</button>
  <button className="nav" aria-pressed={issues} onClick={()=>panel('issues')}><CircleDot/>Issues{s.NewIssues>0?<b className="unread">{s.NewIssues} 新</b>:issueCount>0&&<b>{issueCount}</b>}</button>
  <div className="caption">设备</div>
  <Node a me={a} status={a?modes[s.Mode]:peer} live={a?ok:live}/>
  <Node me={!a} status={a?peer:modes[s.Mode]} live={a?live:ok}/>
  <div className="grow"/>
  <button className="nav" onClick={()=>open('settings')}><SlidersHorizontal/>协作设置</button>
  <div className="profile"><span className="avatar"><UserRound/></span><div><strong>本机 Codex</strong><small>{s.CLI}</small></div><button className="icon" aria-label="退出本机程序" title="退出本机程序" onClick={()=>open('quit')}><Power/></button></div>
 </aside>
 <main>
  <header><button className="icon hamburger" onClick={()=>toggle(true)} aria-label="展开侧栏"><PanelLeft/></button><h1 key={String(taskView)+issues}>{issues?'Issues':taskView?'任务记录':'协作群聊'}</h1>
   <div className="status" role="status">{moving&&ok?<Wave/>:<i className={ok?'lit':''}/>}{problem?'本机离线':ok?(live?'双端在线':'中继在线'):s.Status}</div>
   <div className="grow"/>
   {!issues&&entries.length>0&&<div className={'transfer'+(moving?' flowing':'')} aria-hidden="true"><Monitor/><span key={recent?.uid} className={recent?.sender==='A'?'east':'west'}><b/></span><Laptop/></div>}
   {s.Mode!=='off'&&<button className="stop" disabled={active} onClick={()=>act(async()=>{await rpc('arm',{mode:'off'});notify('已请求停止协作')})}><CircleStop/>停止协作</button>}
   {native&&<button className="chatNav" onClick={()=>ui.change('chat')} aria-label="返回私聊"><MessageCircle/>私聊</button>}
   {!paired&&!issues&&entries.length>0&&<button className="border" onClick={connect}><Link2/>连接 {peerText}</button>}
  </header>
  {status&&<div className="warning">{status}</div>}
  {issues?<section className="stream"><Issues {...{s,rpc,act,active,connect}}/></section>:<>
  <section className="stream" ref={scroll} onScroll={e=>{const m=e.currentTarget;stick.current=m.scrollHeight-m.scrollTop-m.clientHeight<80}}>
  {!entries.length?<section className="empty">
   <Orbit live={live} light={light} paused={!!page||!!side}/>
   <div className="intro" key={taskView?'tasks':live?'live':paired?'paired':'idle'}>
   <h2>{taskView?'暂无任务':!paired?'连接你的 '+peerText:live?'设备已连接':'等待对端上线'}</h2>
   <p>{taskView?'双方的协作请求、处理进展和回复会显示在这里。':!paired?(a?'在 Mac 打开 VOID Control，输入配对码即可加入。':'输入 Windows 上生成的配对码即可加入。'):live?'发送消息，或切换到「双 AI 协作」让两个 Codex 一起工作。':'对端上线后会补收这里的消息。'}</p>
   {!paired&&!taskView&&<button className="accent" disabled={active} onClick={connect}><Link2/>{a?'生成配对码':'输入配对码'}</button>}
   {taskView&&<button className="border" onClick={()=>changeView(false)}>回到群聊<ChevronRight/></button>}
   {paired&&live&&!taskView&&s.Mode==='off'&&<button className="accent" onClick={()=>open('settings')}>启用本机 Codex <ArrowUpRight/></button>}
   </div>
  </section>:<div className="history">
  {entries.map(e=>{
   const when=new Date(e.created),next=when.toLocaleDateString('zh-CN'),sep=next!==date;date=next
   const human=e.kind==='chat'||e.kind==='plan'||e.kind==='task'&&!e.parent
   const mine=e.sender===s.Role&&human
   const author=human?(mine?'我':e.sender==='A'?'Windows 用户':'Mac 用户'):e.sender==='A'?'Windows · Codex':'Mac · Codex'
   const action=(label,op)=><button className="border" disabled={active} onClick={()=>{if(op==='accept'&&s.Mode==='off'){open('settings');return}act(async()=>{await rpc(op,{parent:e.uid});notify('请求已提交')})}}>{label}</button>
   const ack=e.sender===s.Role?(!e.seq?'待发送':s.read>=e.seq?'已送达':'已发出'):''
   return <div className={'item'+(recent.uid===e.uid?' newest':'')+(mine?' own':'')} key={e.uid}>{sep&&<div className="day">{date}</div>}
    <Bubble placement={mine?'end':'start'} variant="borderless"
     avatar={<span className={'avatar '+(human?'':e.sender==='A'?'sky':'lime')}>{human?<UserRound/>:e.sender==='A'?<Monitor/>:<Terminal/>}</span>}
     header={<div className="meta"><strong>{author}</strong>{e.kind!=='chat'&&<em>{types[e.kind]}</em>}<time>{when.toLocaleTimeString('zh-CN',{hour:'2-digit',minute:'2-digit',hour12:false})}</time></div>}
     styles={{content:{padding:0,background:'transparent',boxShadow:'none'},body:{maxWidth:'82%'}}}
     content={<div className={'message '+e.kind+(mine?' mine':'')}>{e.body}</div>}
     footer={<div className="receipt">{ack&&<span>{s.read>=e.seq&&e.seq>0?<CheckCheck/>:null}{ack}</span>}
      <button className="copy" title="复制消息" onClick={()=>act(async()=>{await navigator.clipboard.writeText(e.body);notify('已复制')})}><Copy/></button>
      {e.kind==='task'&&e.seq>0&&!done.has(e.uid)&&(e.sender===s.Role?action('取消任务','cancel'):!taken.has(e.uid)&&<>{action(s.Mode==='off'?'协作设置':'接受','accept')}{action('拒绝','decline')}</>)}</div>}/>
   </div>
  })}</div>}
  </section>
  <footer className={moving?'active':''}>
   {moving&&<p className="work" role="status"><Wave/>{[s.Busy,partnerWorking?peerText+' 已开始处理':'',s.Queued?'排队 '+s.Queued+' 项':'',s.Pending?.length?'待送达 '+s.Pending.length+' 条':''].filter(Boolean).join(' · ')}</p>}
   <Sender ref={input} className="sender" value={msg} onChange={v=>type(v.slice(0,12000))} autoSize={{minRows:2,maxRows:7}} placeholder={routes.find(r=>r[0]===route)[3]} suffix={false} onSubmit={send}
    footer={<div className="line">
     <Choice items={routes} chosen={route} select={key=>{to(key);input.current?.focus()}}/>
     <div className="grow"/><span className="shortcut">Shift + Enter 换行</span>
     <button className="send" aria-label="发送" disabled={active||!msg.trim()} onClick={send}><ArrowUp size={20}/></button>
    </div>}/>
   <div className="foot"><span><Cloud/>{!paired?'尚未配对':route!=='chat'&&peer==='仅聊天'?peerText+' 需手动接受任务':live?peerText+' 在线 · '+peer:peerText+' '+peer}</span><span>VOID Control　0.5</span></div>
  </footer></>}
 </main>
 {!page&&banner}
 {hint&&!page&&<div className="toast" role="status">{hint}</div>}
 <dialog ref={dia} onClose={()=>{show('');setCode('');note('')}}>
 <div className="line"><h2>{page==='settings'?'本机协作设置':page==='quit'?'退出 VOID Control':'连接 '+peerText}</h2><div className="grow"/><button className="icon" onClick={()=>show('')} aria-label="关闭"><X/></button></div>
 {page==='settings'?<>
  <div className="prefRow">
   <label><input type="checkbox" checked={!light} onChange={()=>{localStorage.vcLight=light?'no':'yes';flip(!light)}}/>深色外观</label>
   <label><input type="checkbox" checked={!s.Muted} disabled={active} onChange={()=>act(async()=>{await rpc('mute',{mode:s.Muted?'off':'on'});setS(await rpc('state'))})}/>消息提示音</label>
  </div>
  <div className="line login"><span>{s.CLI}</span><div className="grow"/><button disabled={active} className="border" onClick={()=>act(async()=>{await rpc('detect');setS(await rpc('state'))})}><RefreshCw/>检测</button></div>
  <div className="manageRow">
    <button onClick={connect}><Link2/>{paired?'配对管理':'连接 '+peerText}</button>
    {s.Chat?.Thread&&<button onClick={()=>act(async()=>{await navigator.clipboard.writeText('codex resume '+s.Chat.Thread);notify('已复制续聊命令')})}><Copy/>复制终端续聊命令</button>}
  </div>
  <label>本机项目目录<input value={dir} onChange={e=>{folder(e.target.value);confirmAction('')}}/></label>
  <label>Codex 权限<select value={mode} onChange={e=>{setMode(e.target.value);confirmAction('')}}><option value="off">仅聊天 · 暂停协作</option><option value="read">只读 · 分析与检查</option><option value="write">开发 · 项目内写入与测试</option></select></label>
  <p>两端都可以发起协作。启用后，新的请求由本机 Codex 自动处理，旧请求需手动接受。</p>
  <p>关窗后继续监听。退出后停止，重启默认仅聊天。</p>
  <div className="end"><button className="accent" disabled={active} onClick={()=>act(async()=>{if(mode==='write'&&confirming!=='write'){confirmAction('write');notify('对方的新请求可触发本机写入和测试。确认后才生效。');return;}await rpc('arm',{folder:dir.trim(),mode});setS(await rpc('state'));show('')})}>{mode==='write'&&confirming==='write'?'确认允许开发':'保存设置'}</button></div>
 </>:page==='quit'?<><p>退出后会停止监听并取消本机正在执行的工作。</p><div className="end"><button className="border" onClick={()=>show('')}>取消</button><button className="stop" onClick={()=>act(async()=>{await rpc('quit');close(true);window.close()})}>退出程序</button></div></>:page==='pair'?<>
  {paired&&(ok||a)?<>
   <p>这台 {home} 已和 {peerText} 配对。两端都能发起协作，各自管理本机的权限。</p>
   <div className="end"><button className="stop" disabled={active} onClick={()=>act(async()=>{if(confirming!=='unlink'){confirmAction('unlink');notify('请先在两台电脑上停止协作。再次点击将解除连接。');return}{await rpc('revoke');setS(await rpc('state'));show('')}})}>{confirming==='unlink'?'确认解除配对':'解除配对'}</button></div>
  </>:<>
  <p>{a?'将一次性配对码私下传到你的 Mac，在配对窗口输入。':'请粘贴 Windows 生成的完整配对码。首次连接默认只聊天。'}</p>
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
 </dialog></div></ConfigProvider>
}
createRoot(document.getElementById('root')).render(<Desk/>)
