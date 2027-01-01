import {useState} from 'react'
import {Aperture,Radio,ChevronDown,ArrowUpRight,Github,Copy,FolderCheck,FolderOpen,SlidersHorizontal,Check,Pin} from 'lucide-react'

export function useWorkspaceDrafts(space){
 const [drafts,setDrafts]=useState({})
 const values=drafts[space]||{}
 function update(key){
  return value=>setDrafts(all=>{
   const current=all[space]||{}
   const next=typeof value==='function'?value(current[key]||''):value
   if(current[key]===next)return all
   return {...all,[space]:{...current,[key]:next}}
  })
 }
 return {msg:values.msg||'',type:update('msg'),privateText:values.privateText||'',writePrivate:update('privateText'),
  route:values.route||'task',to:update('route'),drafts,hasDraft:Object.values(drafts).some(d=>d.msg||d.privateText)}
}

function ProjectIcon({item}){
 const Icon=item.ID==='live'?Radio:Aperture
 return <span className={'projectIcon '+item.ID}><Icon/></span>
}

export function WorkspaceRail({items,current,select,manage,active}){
 return <section className="projectRail" aria-label="我的项目">
  <div className="projectRule"><span>项目</span><button onClick={manage} aria-label="项目管理"><SlidersHorizontal/>管理</button></div>
  {items.map(item=><button key={item.ID} className="projectRow" aria-pressed={current.ID===item.ID}
   title={item.Repository} disabled={active} onClick={()=>select(item.ID)}>
   <ProjectIcon item={item}/><span className="projectIdentity"><strong>{item.Name}</strong><small>{item.Draft?'未发送的草稿':item.Repository.split('/')[1]}</small></span>
   {item.Unread>0?<b className="unread">{item.Unread}</b>:item.ID===current.ID?<Check className="projectCheck"/>:null}
  </button>)}
 </section>
}

export function CompactWorkspace({items,current,select,manage,active,children}){
 return <div className="workspaceStrip">
  <label className="compactWorkspace"><ProjectIcon item={current}/><span>{current.Short}</span><ChevronDown/>
   <select aria-label="切换项目" value={current.ID} disabled={active} onChange={e=>select(e.target.value)}>
    {items.map(p=><option key={p.ID} value={p.ID}>{p.Name}{p.Draft?' · 草稿':''}{p.Unread?' · '+p.Unread+' 条未读':''}</option>)}
   </select>
  </label>
  {children}
  <button className="compactManage" aria-label="项目管理" title="项目管理" onClick={manage}><SlidersHorizontal/></button>
 </div>
}

export function WorkspaceSettings({items,current,select,active,paired,legacy,rpc,act,notify}){
 const [path,changePath]=useState(current.Source?current.Folder:current.Suggested||'')
 const [focus,changeFocus]=useState(current.Focus||'')
 const [edited,mark]=useState(false)
 const savePath=()=>act(async()=>{
  await rpc('bindSource',{target:current.ID,folder:path.trim()})
  notify('已绑定本机目录，原有会话会保留')
 })
 const share=()=>act(async()=>{
  await rpc('shareFocus',{body:focus.trim()})
  mark(false)
  notify('项目重点已加入项目聊天')
 })
 const dirty=edited&&focus.trim()!==(current.Focus||'')
 return <div className="workspaceDetails">
  <div className="spaceOptions" role="group" aria-label="选择项目">
   {items.map(p=><button className="spaceOption" key={p.ID} aria-pressed={p.ID===current.ID} disabled={active||dirty} onClick={()=>select(p.ID)}>
    <ProjectIcon item={p}/><span className="projectIdentity"><strong>{p.Name}</strong><small>{p.Repository.split('/')[1]}</small></span>
    {p.ID===current.ID&&<Check className="projectCheck"/>}
   </button>)}
  </div>
  <section className="projectProfile">
   <div className="line">
   <button className="projectRepo" onClick={()=>act(()=>rpc('openRepository',{target:current.ID}))} title={'https://github.com/'+current.Repository}>
    <Github/>{current.Repository}<ArrowUpRight/>
   </button>
   <button className="repoCopy" aria-label="复制仓库地址" title="复制仓库地址" onClick={()=>act(async()=>{await navigator.clipboard.writeText('https://github.com/'+current.Repository);notify('已复制仓库地址')})}><Copy/></button>
   </div>
   <p>{current.Summary}</p>
   <div className="spaceMeta">
    <span><i className={current.Thread?'lit':''}/>{current.Thread?current.Auto?'会话自动同步':'已关联会话':'尚未关联会话'}</span>
    <span>{current.Open||0} 条未解决反馈</span>
   </div>
  </section>
  <div className="focusBox">
   <label htmlFor="workspaceFocus"><Pin/>项目重点</label>
   <textarea id="workspaceFocus" value={edited?focus:current.Focus||''} onChange={e=>{mark(true);changeFocus(e.target.value)}} maxLength={600}
    rows={3} placeholder="写下当前目标、已经确定的需求，或下一步要验证的问题。"/>
   <div className="workspaceTools">
    <small>共享后发到项目聊天，后续 Codex 任务会带上这段内容。</small>
    {dirty&&<button onClick={()=>{mark(false);changeFocus(current.Focus||'')}}>撤销</button>}
    <button className="accent" disabled={active||!paired||!dirty||!focus.trim()} onClick={share}>共享重点</button>
   </div>
  </div>
  <div className="folderBox">
   <label htmlFor="sourceFolder">{current.Source?<FolderCheck/>:<FolderOpen/>}本机源码目录
    <small>{current.Source?'已绑定':current.Suggested?'发现本机源码':'待绑定'}</small>
   </label>
   <div className="sourceLine">
    <input spellCheck={false} id="sourceFolder" value={path} title={path} placeholder="填写该仓库在本机的完整路径" onChange={e=>changePath(e.target.value)}/>
    <button className="border" disabled={active||!path.trim()||current.Source&&path.trim()===current.Folder} onClick={savePath}>绑定目录</button>
   </div>
   <small>{current.Source?'目录只在这台设备使用。':'未绑定时可聊天。需要改源码时，在这台设备上选择仓库根目录。'}绑定后沿用本机协作权限。</small>
  </div>
  {legacy&&current.ID==='live'&&<p className="projectCompatibility">对方升级到 0.9.0 后，才能按直播项目处理任务。</p>}
 </div>
}
