import {useState,useEffect,useRef} from 'react'
import {CircleDot,MessagesSquare,ArrowUpRight} from 'lucide-react'

const labels={chat:'发来一条消息',plan:'发起了协作',task:'发来协作请求',result:'已回复任务',review:'已完成协作总结',cancel:'取消了任务',decline:'拒绝了任务',error:'遇到了问题',issue:'提交了新问题',issue_state:'更新了问题状态'}
const category=kind=>kind?.startsWith('issue')?'issues':'group'
export function useNotice(rpc,screen,info,canRead){
 const seen=useRef(0), [note,set]=useState(null)
 const event=info?.Alert
 const unread=info?.NewChat||0,issues=info?.NewIssues||0
 useEffect(()=>{
  if(!event?.Seq||!event.At||event.Seq<=seen.current||Date.now()-event.At>10000)return
  seen.current=event.Seq
  set(event)
  const timer=setTimeout(()=>{
   set(null)
  },4300)
  return ()=>clearTimeout(timer)
 },[event?.Seq])
 useEffect(()=>{
  if(!note)return
  if(!event?.Seq||screen!=='mini'&&canRead&&document.hasFocus()&&(!note.Workspace||note.Workspace===info?.Workspace)){
   set(null)
   }
 },[event?.Seq,screen,canRead,note,info?.Workspace])
 useEffect(()=>{
  if(!canRead||screen==='mini'||(!unread&&!issues)||!info?.Through)return
  const read=()=>{
   if(document.visibilityState!=='visible'||!document.hasFocus())return
   if(unread)rpc('read',{mode:'chat',through:info.Through}).catch(()=>{})
   if(issues)rpc('read',{mode:'issues',through:info.Through}).catch(()=>{})
  }
  const timer=setTimeout(read,600)
  window.addEventListener('focus',read)
  return ()=>{clearTimeout(timer);window.removeEventListener('focus',read)}
 },[screen,issues,unread,info?.Through,canRead,info?.Workspace,rpc])
 return [note,()=>set(null)]
}
export function Notice({event,info,open,compact=false}){
 const dest=category(event.Kind),issue=dest==='issues'
 const project=event.Workspace==='live'?'老板看台':event.Workspace==='void'?'灵动岛':''
 const count=event.Workspace&&info.Workspace!==event.Workspace?0:issue?info.NewIssues:info.NewChat
 return <button type="button" className={'headsUp'+(compact?' expandedCap':'')} onClick={()=>open(dest)} aria-live="polite">
  <span className="noticeSymbol">{issue?<CircleDot/>:<MessagesSquare/>}</span>
  <span className="noticeBody"><strong>{event.Sender==='A'?'Windows':'Mac'} {labels[event.Kind]||'有新消息'}</strong><small>{project&&project+' · '}{issue?'聊天反馈':'项目聊天'}{count?' · '+count+' 条未读':''}</small></span>
  <ArrowUpRight/>
 </button>
}
