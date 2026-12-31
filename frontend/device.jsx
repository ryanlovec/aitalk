import {Laptop,Monitor} from 'lucide-react'

export const permissions={off:'仅聊天',read:'只读',write:'项目写入'}

export function peerInfo(s,connected){
 const name=s.Role==='A'?'Mac':'Windows'
 const live=!!(connected&&s.paired&&s.online)
 const version=s.peerVersion?'v'+s.peerVersion:'版本未上报'
 const permission=permissions[s.peerMode]||'权限未知'
 if(!s.paired)return {name,live:false,summary:'未配对',access:'未配对',detail:'等待设备配对'}
 const versionText=s.peerVersion?'v'+s.peerVersion+' · ':''
 if(!live){
  const last=s.peerSeen?new Date(s.peerSeen).toLocaleString('zh-CN',{month:'numeric',day:'numeric',hour:'2-digit',minute:'2-digit',hour12:false}):''
  const access=connected?'离线':'状态未知'
  return {name,live,access,summary:access+(s.peerVersion?' · 上次 v'+s.peerVersion:''),detail:last?'上次在线 '+last+' · '+versionText+permission:'等待设备上报'}
 }
 const target=s.peerTarget?' v'+s.peerTarget:''
 const phases={checking:'检查更新中',current:'已是最新版本',waiting:'已下载'+target+'，等待空闲',ready:'准备升级'+target,installing:'正在升级'+target,retry:'检查失败，将重试',blocked:'安装受阻，请在对端检查'}
 const phase=phases[s.peerUpdate]||'等待检查'
 const detail=!s.peerVersion?'此客户端尚未上报版本和升级状态':s.peerAutoUpdate?'自动升级已开启 · '+phase:'自动升级已关闭'
 return {name,live,summary:version+' · '+permission,access:permission,detail,phase:s.peerVersion&&s.peerAutoUpdate&&['installing','blocked','ready','waiting','retry'].includes(s.peerUpdate)?phase:''}
}

export function Device({windows,local,state,peer,connected}){
 const Icon=windows?Monitor:Laptop
 const live=local?connected:peer.live
 const status=local?(state.Update?.Current?'v'+state.Update.Current+' · ':'')+(permissions[state.Mode]||'检测中'):peer.summary
 return <div className="node" title={local?status:peer.detail}>
  <div className={'avatar '+(windows?'sky':'lime')}><Icon size={19}/><i className={live?'lit':''}/></div>
  <div><strong>{windows?'Windows':'Mac'}</strong>{local&&<span className="tag">本机</span>}<small>{status}</small>
   {!local&&peer.phase&&<small className="peerPhase">{peer.phase}</small>}
  </div>
 </div>
}

export function PeerDetails({peer}){
 return <div className="peerDetail">
  <strong>{peer.name} · {peer.summary}</strong>
  <span className={peer.live?'online':''}>{peer.live?'在线':peer.access}</span>
  <small>{peer.detail}</small>
 </div>
}
