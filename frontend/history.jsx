import {useCallback,useLayoutEffect,useRef,useState} from 'react'
import {ArrowUpRight} from 'lucide-react'

// A message can wrap at different widths in the two windows. Keep the first
// visible message and its offset, rather than carrying over a pixel scrollTop.
export function useReadingPosition(visible,channel,screen,last){
 const scroll=useRef(null),positions=useRef({}),pending=useRef(false)
 const [atEnd,end]=useState(true)
 const track=useCallback(()=>{
  const box=scroll.current
  if(!box||!visible||pending.current)return
  const near=box.scrollHeight-box.clientHeight-box.scrollTop<42
  end(near)
  if(near){delete positions.current[channel];return}
  const list=box.querySelector('.history')
  if(!list)return
  const top=box.getBoundingClientRect().top
  const item=Array.from(list.children).find(child=>child.getBoundingClientRect().bottom>top)
  if(item)positions.current[channel]={id:item.dataset.message,offset:item.getBoundingClientRect().top-top}
 },[channel,visible])
 const toBottom=()=>{delete positions.current[channel];end(true);if(scroll.current)scroll.current.scrollTop=scroll.current.scrollHeight}
 useLayoutEffect(()=>{
  const box=scroll.current
  if(!visible||!box)return
  let id
  function restore(){
   const anchor=positions.current[channel]
   const item=anchor&&Array.from(box.querySelectorAll('[data-message]')).find(m=>m.dataset.message===anchor.id)
   pending.current=true
   if(item)box.scrollTop+=item.getBoundingClientRect().top-box.getBoundingClientRect().top-anchor.offset
   else box.scrollTop=box.scrollHeight
   end(box.scrollHeight-box.clientHeight-box.scrollTop<42)
   cancelAnimationFrame(id)
   id=requestAnimationFrame(()=>{pending.current=false})
  }
  restore()
  const observer=new ResizeObserver(restore)
  observer.observe(box)
  const list=box.querySelector('.history')
  if(list)observer.observe(list)
  return ()=>{observer.disconnect();cancelAnimationFrame(id);pending.current=false}
 },[visible,channel,screen,last])
 return {scroll,track,toBottom,atEnd}
}

export function ProjectPreview({preview,active,confirm,settings}){
 return <>
  {preview.Context&&<p className="previewContext">{preview.Context}</p>}
  <p className="projectPath" title={preview.Folder}>{preview.Folder}</p>
  <p>{preview.Thread?'接着上次的项目会话':'在该目录新建项目会话'}，把下方 {preview.Count} 条记录交给本机 Codex 整理。本批使用一次模型额度。回复保留在本机。</p>
  <pre className="projectExcerpt">{preview.Text}</pre>
  <p>{preview.Limited?'本批只包含部分记录。':''}不包含本机私聊、Issues 或待发送消息。不会自动执行聊天里的操作。</p>
  <p>自动同步会合并短时间内的新消息，每批调用一次 Codex。识别到具体问题时，聊天内会出现一张双方可见的反馈卡片。</p>
  <div className="end"><button onClick={settings}>更改目录</button>
   <button disabled={active||!preview.Count} onClick={()=>confirm('once')}>仅本次</button>
   <button className="accent" disabled={active||!preview.Count} onClick={()=>confirm('auto')}>{preview.Thread?'打开自动同步':'创建并自动同步'}<ArrowUpRight/></button>
  </div>
 </>
}
