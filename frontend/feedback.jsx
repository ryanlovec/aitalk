import {useEffect,useRef} from 'react'
import {CircleDot,CheckCircle2,LoaderCircle} from 'lucide-react'

// The custom Sender footer has its own send button. Use its callback for
// both textareas and return false to skip the Sender's second key handler.
export function sendOnEnter(event,send){
 if(event.key!=='Enter')return
 const key=event.nativeEvent||event
 if(event.defaultPrevented||key.isComposing||key.keyCode===229||event.shiftKey||event.ctrlKey||event.altKey||event.metaKey)return false
 event.preventDefault()
 if(!event.repeat)send()
 return false
}

const states={open:'待处理',doing:'处理中',done:'已解决'}
const sourcePrefix='feedback_'

// The issue projection includes pending transitions and older cards which
// are no longer in the limited event window. Keep one card per issue.
export function timeline(state){
 const messages=[...(state?.events||[]),...(state?.Pending||[])].filter(e=>!e.kind.startsWith('issue'))
 const items=new Map(messages.map(e=>[e.uid,e]))
 const attached=new Map(),others=[]
 for(const issue of state?.Issues||[]){
  const origin=issue.ID.startsWith(sourcePrefix)?items.get(issue.ID.slice(sourcePrefix.length)):null
  const entry={kind:'issue',uid:issue.ID,created:issue.Created,sender:origin?.sender||issue.Author,issue,source:origin}
  if(origin)attached.set(origin.uid,entry)
  else others.push(entry)
 }
 const byDate=[...messages,...others].sort((a,b)=>a.created-b.created)
 return byDate.flatMap(e=>attached.has(e.uid)?[e,attached.get(e.uid)]:[e])
}

export function FeedbackCard({issue,source,me,paired,active,onChange}){
 const state=states[issue.Status]?issue.Status:'open'
 const Icon=state==='done'?CheckCircle2:state==='doing'?LoaderCircle:CircleDot
 const sender=source?.sender||issue.Author
 const who=sender===me?'我':sender==='A'?'Windows':'Mac'
 return <article className={'feedbackCard '+state} tabIndex="-1" data-feedback={issue.ID} aria-label={'反馈 · '+issue.Title}>
  <div className="feedbackTop">
   <Icon/><span>{who} · AI 反馈</span><div className="grow"/>
   {issue.Pending&&<small>同步中</small>}
   <select value={state} disabled={active||issue.Pending||!paired} aria-label="修改反馈状态" onChange={e=>onChange(issue.ID,e.target.value)}>
    {Object.entries(states).map(([id,name])=><option key={id} value={id}>{name}</option>)}
   </select>
  </div>
  <strong>{issue.Title}</strong>
  {!source&&issue.Description!==issue.Title&&<p>{issue.Description}</p>}
  {issue.Updated>issue.Created&&<small>{issue.UpdatedBy===me?'我':issue.UpdatedBy==='A'?'Windows':'Mac'} 已更新 · {new Date(issue.Updated).toLocaleTimeString('zh-CN',{hour:'2-digit',minute:'2-digit',hour12:false})}</small>}
 </article>
}

// Keep the native panel at regular window level during text input.
// Composition and candidate selection must not be interpreted as a send.
export function useTextEntry(native,screen,dialog,rpc){
 const composing=useRef(false)
 useEffect(()=>{
  let last=false
  const notify=(on)=>{
   if(!native||on===last)return
   last=on
   rpc('editing',{mode:on?'on':'off'}).catch(()=>{})
  }
  const focus=()=>notify(composing.current||!!document.activeElement?.matches('input:not([type=checkbox]),textarea,[contenteditable=true],select'))
  const start=()=>{composing.current=true;notify(true)}
  const finish=()=>{composing.current=false;focus()}
  const blur=()=>queueMicrotask(focus)
  const key=e=>{
   if((e.key==='Enter'||e.key==='Escape')&&(composing.current||e.isComposing||e.keyCode===229))e.stopPropagation()
  }
  document.addEventListener('compositionstart',start,true)
  document.addEventListener('compositionend',finish,true)
  document.addEventListener('focusin',focus,true)
  document.addEventListener('focusout',blur,true)
  window.addEventListener('keydown',key,true)
  focus()
  return ()=>{
   document.removeEventListener('compositionstart',start,true)
   document.removeEventListener('compositionend',finish,true)
   document.removeEventListener('focusin',focus,true)
   document.removeEventListener('focusout',blur,true)
   window.removeEventListener('keydown',key,true)
   composing.current=false;notify(false)
  }
 },[screen,dialog,native,rpc])
 return composing
}
