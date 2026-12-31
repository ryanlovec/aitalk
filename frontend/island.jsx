import {Orbit} from './orbit'
import {useEffect,useRef,useState} from 'react'
import {ArrowUp,ArrowUpRight,Square,RefreshCw,ShieldCheck,CircleDot,CheckCheck,Plus,X,ChevronRight} from 'lucide-react'

const opts=new URLSearchParams(location.search)
export const native=opts.has('island')
const inset=Math.min(80,Number(opts.get('inset'))||0)
if(native){
 const style=document.documentElement.style
 style.setProperty('--inset',inset+'px')
 style.setProperty('--cap-width',Math.max(208,Math.min(560,Number(opts.get('cap'))||208))+'px')
}
const screens=['mini','chat','panel']

export function useIsland(dialog){
 const [screen,set]=useState(native?'mini':'panel')
 const current=useRef(screen),finish=useRef(0)
 const [folding,fold]=useState(false)
 useEffect(()=>()=>clearTimeout(finish.current),[])
 const hide=useRef(),hover=useRef(),recentKey=useRef(0),quietUntil=useRef(0)
 function change(next){
  if(!native||!screens.includes(next))return
  clearTimeout(hide.current)
  clearTimeout(hover.current)
  if(next===current.current)return
  clearTimeout(finish.current)
  current.current=next
  if(next==='mini'){
   quietUntil.current=Date.now()+450
   if(!matchMedia('(prefers-reduced-motion: reduce)').matches){
    fold(true)
    finish.current=setTimeout(()=>{fold(false);set('mini')},202)
    return
   }
  }
  fold(false)
  set(next)
 }
 useEffect(()=>{
  if(!native)return
  function leave(){
   clearTimeout(hover.current)
   clearTimeout(hide.current)
   if(dialog||screen==='mini')return
   const later=()=>{
    if(Date.now()-recentKey.current<1650){hide.current=setTimeout(later,650);return}
    change('mini')
   }
   hide.current=setTimeout(later,screen==='chat'?850:1400)
  }
  function enter(){clearTimeout(hide.current)}
  function reenter(){enter();if(screen!=='mini'&&current.current==='mini')change(screen)}
  function collapse(){if(!dialog)change('mini')}
  function key(e){
   if(e.key==='Escape'&&!dialog)collapse()
   else recentKey.current=Date.now()
  }
  const el=document.documentElement
  el.addEventListener('pointerleave',leave)
  el.addEventListener('pointerenter',reenter)
  el.addEventListener('pointermove',enter)
  window.addEventListener('blur',leave)
  window.addEventListener('keydown',key)
  window.addEventListener('void-collapse',collapse)
  return ()=>{
   clearTimeout(hide.current)
   clearTimeout(hover.current)
   el.removeEventListener('pointerleave',leave)
   el.removeEventListener('pointerenter',reenter)
   el.removeEventListener('pointermove',enter)
   window.removeEventListener('blur',leave)
   window.removeEventListener('keydown',key)
   window.removeEventListener('void-collapse',collapse)
  }
 },[screen,dialog])
 return {screen,folding,change,hover:()=>{if(Date.now()<quietUntil.current)return;clearTimeout(hover.current);hover.current=setTimeout(()=>change('chat'),120)}}
}

function Jewel({busy=false}){
 return <svg viewBox="0 0 48 48" className={'jewel'+(busy?' spinning':'')} aria-hidden="true">
  <defs><linearGradient id="jewel" x1="0" y1="0" x2="1" y2="1"><stop stopColor="#7f9eff"/><stop offset=".52" stopColor="#dbf6ff"/><stop offset="1" stopColor="#6ce6c6"/></linearGradient></defs>
  <g stroke="url(#jewel)" fill="none" strokeWidth="1.4">{[0,30,60,90,120,150].map(a=><ellipse key={a} cx="24" cy="24" rx="12" ry="21" transform={'rotate('+a+' 24 24)'}/>)}</g><circle cx="24" cy="24" r="4" fill="#b8f8ea"/>
 </svg>
}
export function Capsule({info,ui}){
 return <button type="button" className="cap" aria-label="展开 VOID 灵动岛" onPointerEnter={ui.hover} onClick={()=>ui.change('chat')}>
  <span><Jewel busy={info.Working}/>{!inset&&<strong>VOID</strong>}</span>
  <span>{info.NewChat+info.NewIssues>0?<b className="unread">{info.NewChat+info.NewIssues}</b>:info.Count>0&&<b>{info.Count}</b>}{info.Working?<span className="wave">{[0,1,2,3].map(i=><b key={i} style={{animationDelay:(-i*.25)+'s'}}/>)}</span>:<i className={info.online&&info.paired?'linked':info.Connected?'ready':''}/>}</span>
 </button>
}
export function IslandHeader({s,isPrivate,select,openPanel}){
 const busy=isPrivate?s.Chat?.Working:!!s.Busy||s.peerBusy&&s.online
 return <div className="quickHead">
  <Jewel busy={busy}/>
  <div className="channelTabs" role="group" aria-label="聊天频道">
   <button aria-pressed={!isPrivate} onClick={()=>select('group')}>项目聊天{s.NewChat>0&&<b className="unread">{s.NewChat}</b>}</button>
   <button aria-pressed={isPrivate} onClick={()=>select('private')}>本机私聊</button>
  </div>
  <div className="grow"/>
  {s.NewIssues>0&&<button className="issueLink" onClick={()=>openPanel('issues')}><CircleDot/>Issues <b className="unread">{s.NewIssues}</b></button>}
  <button className="workspaceLink" aria-label="打开协作面板" onClick={()=>openPanel(isPrivate?'private':'group')}>协作区<ArrowUpRight/></button>
 </div>
}

export function PrivateChat({s,light,openPanel,text,setText,rpc,act,active,hint,problem}){
 const box=useRef(null),log=useRef(null),pin=useRef(true)
 const chat=s.Chat||{},lines=chat.Lines||[]
 const paired=s.paired
 const restored=useRef('')
 useEffect(()=>{
  if(!chat.Thread||chat.Working||chat.Error||lines.length||s.CLI!=='ChatGPT 已登录'||restored.current===chat.Thread)return
  restored.current=chat.Thread
  rpc('reloadChat').catch(()=>{restored.current=''})
 },[chat.Thread,chat.Working,chat.Error,s.CLI,lines.length])
 const ask=()=>{
  const body=text.trim()
  if(!body||active||chat.Working)return
  act(async()=>{
   await rpc('ask',{body})
   setText(prev=>prev.trim()===body?'':prev)
   pin.current=true
   box.current?.focus()
  })
 }
 useEffect(()=>{if(log.current&&pin.current)log.current.scrollTop=log.current.scrollHeight},[lines.length,chat.Partial,chat.Working])
 const btn=(icon,label,action,disabled=false)=><button className="quiet" aria-label={label} title={label} disabled={disabled||active} onClick={action}>{icon}</button>
 return <section className="localConversation">
  <div className="privateLog" ref={log} onScroll={e=>{const b=e.currentTarget;pin.current=b.scrollHeight-b.clientHeight-b.scrollTop<55}}>
   {!lines.length&&!chat.Working&&<div className="hello">
    <Orbit live={s.online&&s.paired&&s.Connected} light={light} paused={false}/><h2>{chat.Thread?'继续你的对话':'想聊点什么？'}</h2>
    <p>{chat.Thread?'可接着在本机 Codex 里的对话聊。':'直接和本机 Codex 聊天。普通对话只在本机显示。'}</p>
    {chat.Thread?<button onClick={()=>act(()=>rpc('reloadChat'))}><RefreshCw/>读取最近消息</button>:!paired?<button onClick={()=>openPanel('pair')}><ArrowUpRight/>连接另一台设备</button>:null}
   </div>}
   {lines.map((l,i)=><div key={i} className={'localItem'+(l.User?' own':'')}>
    <div className="meta"><strong>{l.User?'我':'本机 Codex'}</strong></div>
    <div className={'message '+(l.User?'mine meLine':'aiLine')}>{l.Text}</div>
   </div>)}
   {chat.Working&&<div className="aiLine liveAnswer">{chat.Partial||(text||lines.length||!chat.Thread?'Codex 正在处理…':'正在读取本机记录…')}</div>}
   {chat.Note&&<div className="notice" role="status">{chat.Note}</div>}
  </div>
  {(problem||hint||chat.Error)&&<div role="alert" className="quickError">{problem||hint||chat.Error}</div>}
  {chat.Thread&&<div className="handoff">
   <button disabled={chat.Working||active} onClick={()=>act(()=>rpc('continue'))}>在 Codex 中继续<ArrowUpRight/></button>
   {lines.length>0&&btn(<RefreshCw/>,'读取 Codex 最新消息',()=>act(()=>rpc('reloadChat')),chat.Working)}
  </div>}
  <div className="privateComposer">
   <textarea ref={box} value={text} maxLength={8000} onChange={e=>setText(e.target.value)} rows="2" placeholder="问问 Codex，或说说哪里不好用…" aria-label="和本机 Codex 聊天"
    onKeyDown={e=>{if(e.key==='Enter'&&!e.shiftKey&&!e.nativeEvent.isComposing&&e.keyCode!==229){e.preventDefault();ask()}}}/>
   <div className="privateActions">
    <button role="switch" aria-checked={!!chat.AutoFeedback} onClick={()=>act(()=>rpc('autoFeedback',{mode:chat.AutoFeedback?'off':'on'}))} title="切换问题摘要自动同步，聊天原文不会进入群聊"><ShieldCheck/>{chat.AutoFeedback?paired?'只同步问题摘要':'未配对 · 仅本机':'反馈同步已关'}</button>
    <span className="grow"/>
    {chat.Working?<button className="send" aria-label="停止回复" onClick={()=>act(()=>rpc('stopChat'))}><Square/></button>:<button className="send" aria-label="发送给本机 Codex" disabled={active||!text.trim()} onClick={ask}><ArrowUp/></button>}
   </div>
  </div>
 </section>
}

const states={open:'待处理',doing:'处理中',done:'已解决'}
export function Issues({s,act,rpc,active,connect,issueDraft,editDraft}){
 const [filter,set]=useState('all'),[chosen,focus]=useState('')
 const {title,desc,adding}=issueDraft
 const items=[...(s.Issues||[])].sort((a,b)=>b.Updated-a.Updated)
 const filtered=items.filter(it=>filter==='all'||it.Status===filter)
 function add(e){e.preventDefault()
  act(async()=>{
   await rpc('addIssue',{body:title.trim()+'\n'+desc.trim()})
   editDraft({title:'',desc:'',adding:false});set('all')
  })
 }
 return <div className="issueList">
  <div className="issueBar">{Object.entries({all:'全部',...states}).map(([key,label])=><button key={key} aria-pressed={filter===key} onClick={()=>set(key)}>{label}<span>{key==='all'?items.length:items.filter(i=>i.Status===key).length}</span></button>)}
   <span className="grow"/>{s.paired&&<button className="border" onClick={()=>editDraft({adding:!adding,title:'',desc:''})}>{adding?<X/>:<Plus/>}{adding?'取消':'记录问题'}</button>}</div>
  {adding&&<form onSubmit={add} className="issueForm">
   <input placeholder="问题标题" aria-label="问题标题" value={title} maxLength={72} onChange={e=>editDraft({...issueDraft,title:e.target.value})} required/>
   <textarea placeholder="写下实际现象、复现操作和预期结果。请勿填写个人资料或密钥。" aria-label="问题说明" rows={3} maxLength={1150} value={desc} onChange={e=>editDraft({...issueDraft,desc:e.target.value})} required/>
   <button className="accent" disabled={active||!desc.trim()||!title.trim()}>共享给对方</button>
  </form>}
  {!filtered.length&&!adding&&<div className="noIssues"><CheckCheck size={32}/><h2>{filter==='all'?'暂无反馈':'没有'+states[filter]+'的问题'}</h2><p>在灵动岛里告诉 Codex 遇到的问题，摘要会出现在这里。<br/>两端都能更新状态，普通私聊不会出现在列表里。</p>{!s.paired&&<button className="accent" onClick={connect}>连接另一台设备<ChevronRight/></button>}</div>}
  {filtered.map(issue=><article className="issue" key={issue.ID}>
   <div className="issueTop">
    <button className="issueTitle" aria-expanded={chosen===issue.ID} onClick={()=>focus(chosen===issue.ID?'':issue.ID)}>
     <CircleDot className={issue.Status}/><strong>{issue.Title}</strong>
    </button>
    <select value={issue.Status} aria-label="修改问题状态" disabled={active||issue.Pending||!s.paired} onChange={e=>{const mode=e.target.value;act(()=>rpc('issueState',{parent:issue.ID,mode}))}}>{Object.entries(states).map(([key,label])=><option key={key} value={key}>{label}</option>)}</select>
   </div>
   <div className="issueMeta">{issue.Author==='A'?'Windows':'Mac'} 提交 · {new Date(issue.Created).toLocaleString('zh-CN',{month:'short',day:'numeric',hour:'2-digit',minute:'2-digit'})}{issue.Pending?' · 待送达':issue.Updated>issue.Created?' · '+(issue.UpdatedBy==='A'?'Windows':'Mac')+' 更新':''}</div>
   <p className={chosen===issue.ID?'':'clipped'}>{issue.Description}</p>
  </article>)}
 </div>
}
