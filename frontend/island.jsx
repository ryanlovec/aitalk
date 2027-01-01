import {FeedbackCard,useTextEntry,sendOnEnter} from './feedback'
import {Orbit} from './orbit'
import {useEffect,useLayoutEffect,useRef,useState} from 'react'
import {ArrowUp,ArrowUpRight,Square,RefreshCw,ShieldCheck} from 'lucide-react'

const opts=new URLSearchParams(location.search)
export const native=opts.has('island')
const inset=Math.min(80,Number(opts.get('inset'))||0)
if(native){
 const style=document.documentElement.style
 style.setProperty('--inset',inset+'px')
 style.setProperty('--open-inset',Math.min(80,Math.max(inset,Number(opts.get('openInset'))||0))+'px')
 style.setProperty('--cap-width',Math.max(192,Math.min(560,Number(opts.get('cap'))||192))+'px')
}
const screens=['mini','chat','panel']

export function useIsland(dialog,rpc){
 const [screen,set]=useState(native?'mini':'panel')
 const composing=useTextEntry(native,screen,dialog,rpc)
 const current=useRef(screen),finish=useRef(0)
 const [folding,fold]=useState(false)
 useEffect(()=>()=>clearTimeout(finish.current),[])
 const hide=useRef(),hover=useRef(),recentKey=useRef(0),quietUntil=useRef(0)
 function pauseHover(){
  clearTimeout(hover.current)
  quietUntil.current=Date.now()+450
 }
 function change(next){
  if(!native||!screens.includes(next))return
  clearTimeout(hide.current)
  clearTimeout(hover.current)
  if(next===current.current)return
  clearTimeout(finish.current)
  current.current=next
  if(next==='mini'){
   pauseHover()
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
    if(composing.current||Date.now()-recentKey.current<1650){hide.current=setTimeout(later,650);return}
    change('mini')
   }
   hide.current=setTimeout(later,screen==='chat'?850:1400)
  }
  function enter(){clearTimeout(hide.current)}
  function reenter(){enter();if(screen!=='mini'&&current.current==='mini')change(screen)}
  function collapse(){if(!dialog&&!composing.current)change('mini')}
  function key(e){
   if(e.isComposing||composing.current||e.keyCode===229)return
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
 return {screen,folding,change,pauseHover,hover:()=>{if(Date.now()<quietUntil.current)return;clearTimeout(hover.current);hover.current=setTimeout(()=>change('chat'),120)}}
}

// Serialize native changes so a late mini/idle response cannot override an
// open editor. Retry only the most recent layout after a transient failure.
export function useIslandLayout(ui,surface,idle,rpc,notify){
 const pending=useRef(Promise.resolve())
 useLayoutEffect(()=>{
  if(!native)return
  document.documentElement.dataset.surface=surface
  const reduced=matchMedia('(prefers-reduced-motion: reduce)').matches
  const alert=surface==='alert'
  if(alert)ui.pauseHover()
  let stopped=false,timer,attempts=0
  function send(){
   pending.current=pending.current.then(async()=>{
    if(stopped)return
    try{
     await rpc('layout',{mode:surface,idle,kind:reduced?'instant':'motion'},AbortSignal.timeout?.(3000))
    }catch(e){
     if(stopped)return
     if(++attempts===3)notify('窗口状态同步失败，正在重试')
     timer=setTimeout(send,Math.min(5000,250*2**(attempts-1)))
    }
   })
  }
  send()
  return ()=>{
   stopped=true
   clearTimeout(timer)
   // Swapping the banner for a button can fire pointerenter without a move.
   if(alert)ui.pauseHover()
  }
 },[surface,idle])
}

function Jewel({busy=false}){
 return <svg viewBox="0 0 48 48" className={'jewel'+(busy?' spinning':'')} aria-hidden="true">
  <defs><linearGradient id="jewel" x1="0" y1="0" x2="1" y2="1"><stop stopColor="#7f9eff"/><stop offset=".52" stopColor="#dbf6ff"/><stop offset="1" stopColor="#6ce6c6"/></linearGradient></defs>
  <g stroke="url(#jewel)" fill="none" strokeWidth="1.4">{[0,30,60,90,120,150].map(a=><ellipse key={a} cx="24" cy="24" rx="12" ry="21" transform={'rotate('+a+' 24 24)'}/>)}</g><circle cx="24" cy="24" r="4" fill="#b8f8ea"/>
 </svg>
}
export function Capsule({info,ui}){
 const unread=(info.NewChat||0)+(info.NewIssues||0)
 const count=unread||info.Count||0
 return <button type="button" className={inset?'cap notched':'cap'} aria-label="展开 VOID 灵动岛" onPointerEnter={ui.hover} onClick={()=>ui.change('chat')}>
  <span><Jewel busy={info.Working}/>{!inset&&<strong>VOID</strong>}</span>
  <span>{count>0&&<b className={unread?'unread':''}>{count>99?'99+':count}</b>}{info.Working?<span className="wave">{[0,1,2,3].map(i=><b key={i} style={{animationDelay:(-i*.25)+'s'}}/>)}</span>:<i className={info.online&&info.paired?'linked':info.Connected?'ready':''}/>}</span>
 </button>
}
export function IslandHeader({s,isPrivate,select,openPanel,links}){
 const busy=isPrivate?s.Chat?.Working:!!s.Busy||s.peerBusy&&s.online
 return <div className="quickHead">
  <Jewel busy={busy}/>
  <div className="channelTabs" role="group" aria-label="聊天频道">
   <button aria-pressed={!isPrivate} onClick={()=>select('group')}>项目聊天{s.NewChat>0&&<b className="unread">{s.NewChat}</b>}</button>
   <button aria-pressed={isPrivate} onClick={()=>select('private')}>本机私聊</button>
  </div>
  <div className="grow"/>
  {links}
  <button className="workspaceLink" aria-label="打开协作面板" onClick={()=>openPanel(isPrivate?'private':'group')}>协作区<ArrowUpRight/></button>
 </div>
}

export function PrivateChat({s,light,openPanel,text,setText,rpc,act,active,hint,problem}){
 const box=useRef(null),log=useRef(null),pin=useRef(true)
 const chat=s.Chat||{},lines=chat.Lines||[]
 const paired=s.paired
 const cards=new Map((s.Issues||[]).filter(it=>it.Author===s.Role).map(it=>[it.Title+'\n'+it.Description,it]))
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
 useEffect(()=>{if(log.current&&pin.current)log.current.scrollTop=log.current.scrollHeight},[lines.length,chat.Partial,chat.Working,cards.size])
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
    {l.Feedback&&cards.has(l.Feedback)&&<FeedbackCard issue={cards.get(l.Feedback)} me={s.Role} paired={paired} active={active} onChange={(parent,mode)=>act(()=>rpc('issueState',{parent,mode}))}/>}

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
    onKeyDown={e=>sendOnEnter(e,ask)}/>
   <div className="privateActions">
    <button role="switch" aria-checked={!!chat.AutoFeedback} onClick={()=>act(()=>rpc('autoFeedback',{mode:chat.AutoFeedback?'off':'on'}))} title="切换问题摘要自动同步，聊天原文不会进入群聊"><ShieldCheck/>{chat.AutoFeedback?paired?'只同步问题摘要':'未配对 · 仅本机':'反馈同步已关'}</button>
    <span className="grow"/>
    {chat.Working?<button className="send" aria-label="停止回复" onClick={()=>act(()=>rpc('stopChat'))}><Square/></button>:<button className="send" aria-label="发送给本机 Codex" disabled={active||!text.trim()} onClick={ask}><ArrowUp/></button>}
   </div>
  </div>
 </section>
}

