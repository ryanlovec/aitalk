import {useState,useEffect,useRef} from 'react'
import {CircleDot,MessagesSquare,ArrowUpRight} from 'lucide-react'

const labels={chat:'发来一条消息',plan:'发起了协作',task:'发来协作请求',result:'已回复任务',review:'已完成协作总结',cancel:'取消了任务',decline:'拒绝了任务',error:'遇到了问题',issue:'提交了新问题',issue_state:'更新了问题状态'}
const category=kind=>kind?.startsWith('issue')?'issues':'group'
export function useNotice(rpc,screen,info,view,canRead){
 const seen=useRef(0), mode=useRef(screen),[note,set]=useState(null)
 const event=info?.Alert
 const unread=view==='issues'?info?.NewIssues:info?.NewChat
 useEffect(()=>{
  mode.current=screen
 },[screen])
 useEffect(()=>{
  if(!event?.Seq||!event.At||event.Seq<=seen.current||Date.now()-event.At>10000)return
  seen.current=event.Seq
  set(event)
  if(screen==='mini')rpc('layout',{mode:'alert'}).catch(()=>{})
  const timer=setTimeout(()=>{
   set(null)
   if(mode.current==='mini')rpc('layout',{mode:'mini'}).catch(()=>{})
  },4300)
  return ()=>clearTimeout(timer)
 },[event?.Seq])
 useEffect(()=>{
  if(!note)return
  if(!event?.Seq||screen!=='mini'&&screen==='panel'&&category(note.Kind)===view&&canRead&&document.hasFocus()){
   set(null)
   if(screen==='mini')rpc('layout',{mode:'mini'}).catch(()=>{})
  }
 },[event?.Seq,view,screen,canRead,note])
 useEffect(()=>{
  if(!canRead||screen!=='panel'||!unread||!info?.Through)return
  const read=()=>{if(document.visibilityState==='visible'&&document.hasFocus())rpc('read',{mode:view==='issues'?'issues':'chat',through:info.Through}).catch(()=>{})}
  const timer=setTimeout(read,600)
  window.addEventListener('focus',read)
  return ()=>{clearTimeout(timer);window.removeEventListener('focus',read)}
 },[screen,view,unread,info?.Through,canRead])
 return [note,()=>set(null)]
}
export function Notice({event,info,open,compact=false}){
 const dest=category(event.Kind),issue=dest==='issues',count=issue?info.NewIssues:info.NewChat
 return <button type="button" className={'headsUp'+(compact?' expandedCap':'')} onClick={()=>open(dest)} aria-live="polite">
  <span className="noticeSymbol">{issue?<CircleDot/>:<MessagesSquare/>}</span>
  <span className="noticeBody"><strong>{event.Sender==='A'?'Windows':'Mac'} {labels[event.Kind]||'有新消息'}</strong><small>{issue?'Issues':'协作群聊'}{count?' · '+count+' 条未读':''}</small></span>
  <ArrowUpRight/>
 </button>
}
