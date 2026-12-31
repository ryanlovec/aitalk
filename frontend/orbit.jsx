import {memo,useLayoutEffect,useRef} from 'react'

// A projected ribbon on either side of the mark. The two ribbons remain
// separate until the remote heartbeat actually reaches this client.
const tau=Math.PI*2,{sin,cos,exp,pow}=Math
const smooth=t=>t*t*(3-2*t)
function drawOrbit(canvas,settings){
 const ctx=canvas.getContext('2d',{alpha:true})
 if(!ctx)return ()=>{}
 const motion=matchMedia('(prefers-reduced-motion: reduce)')
 let width=0,height=0,scale=1,time=0,prev=0,raf=0,shown=false
 let targetX=0,targetY=0,x=0,y=0,join=settings.current.live?1:0
 let ripple=4,wasLive=settings.current.live,detail=1,slow=0
 let seed=9
 const rand=()=>((seed=seed*16807%2147483647)-1)/2147483646
 const motes=Array.from({length:960},()=>[rand(),rand(),rand(),rand()])
 const onMove=e=>{
  if(e.pointerType==='touch'||motion.matches)return
  const box=canvas.getBoundingClientRect()
  targetX=(e.clientX-box.left)/box.width-.5
  targetY=(e.clientY-box.top)/box.height-.5
 }
 const leave=()=>{targetX=targetY=0}
 const pulse=()=>{if(!motion.matches)ripple=0}
 const draw=now=>{
  raf=0
  if(!shown||document.hidden||!height||!width)return
  const reduced=motion.matches
  const dt=reduced?0:Math.min(.05,(now-prev)/1000)
  if(!reduced&&dt<(detail===1?0.014:0.031)){raf=requestAnimationFrame(draw);return}
  prev=now
  const {live,light,paused}=settings.current
  if(wasLive!==live){if(live)pulse();wasLive=live}
  if(!reduced&&!paused)raf=requestAnimationFrame(draw)
  const start=performance.now()
  time+=dt
  const ease=1-exp(-dt*6)
  join+=reduced?Number(live)-join:(Number(live)-join)*ease
  x=reduced?0:x+(targetX-x)*ease
  y=reduced?0:y+(targetY-y)*ease
  ripple=reduced?4:ripple+dt
  const w=width,h=height,t=time
  const r=Math.min(h*.225,w*.099,84)
  const power=ripple>1.4?0:sin(Math.PI*ripple/1.4)*exp(-ripple*1.6)
  const cx=w*.5+x*r*.17,cy=h*.5+y*r*.14
  ctx.setTransform(scale,0,0,scale,0,0)
  ctx.clearRect(0,0,w,h)
  ctx.translate(cx,cy)
  const sw=Math.max(cx,w-cx)
  const ice=light?'34,80,161':'126,172,255',sea=light?'0,117,110':'103,233,210'
  const bright=light?'16,66,112':'225,246,255'
  const color=(rgb,a)=>'rgba('+rgb+','+Math.max(0,Math.min(1,a))+')'
  const glow=(u,v,rx,ry,hue,a)=>{
   ctx.save();ctx.translate(u,v);ctx.scale(rx,ry)
   const g=ctx.createRadialGradient(0,0,0,0,0,1)
   g.addColorStop(0,color(hue,a));g.addColorStop(.42,color(hue,a*.36));g.addColorStop(1,color(hue,0))
   ctx.fillStyle=g;ctx.fillRect(-1,-1,2,2);ctx.restore()
  }
  glow(-r*1.3,0,r*4,h*.54,ice,light?.09:.13)
  glow(r*1.3,0,r*4,h*.54,sea,light?.08:.11)
  // Stars have different depths. Keep them out of the text below the scene.
  for(let i=0;i<220;i++){
   const [u,v,d,q]=motes[i]
   const a=(u-.5)*w+x*d*28, b=(v-.5)*h+y*d*25, size=.5+d*.88
   ctx.fillStyle=color(bright,(.34+.22*sin(2*q*t+i))*sin(v*Math.PI)*sin(u*Math.PI))
   ctx.fillRect(a,b,size,size)
  }
  ctx.globalCompositeOperation=light?'source-over':'lighter'
  const tilt=-.19+.055*sin(t*.47)+y*.22
  const pitch=.27+.045*sin(t*.68)+x*.13
  const extent=sw*1.02
  const points=detail===1?104:70
  const strands=detail===1?54:36
  const tiltAt=(u,side)=>side*tilt*r*(1.18+u*.7)
  for(const side of [-1,1]){
   const hue=side<0?ice:sea
   const root=r*(1.36-.54*join)
   const span=extent-root
   const fog=ctx.createLinearGradient(side*root,0,side*extent,0)
   fog.addColorStop(0,color(bright,join*.54))
   fog.addColorStop(.055,color(bright,.94))
   fog.addColorStop(.22,color(hue,.83))
   fog.addColorStop(.61,color(hue,.53))
   fog.addColorStop(.81,color(hue,.21))
   fog.addColorStop(1,color(hue,0))
   // Thread coordinates are on a slowly twisting elliptical tube.
   const ring=new Float32Array(points*5+5)
   for(let i=0;i<=points;i++){
    const u=i/points,at=i*5, a=(u*6.9-t*.81+side*.42)
    const swell=(1-exp(-u*5.7))
    const radius=r*(.05+swell*(.63+.16*sin(a)))
    const wave=power*r*.45*exp(-pow((u-ripple*.87)*7,2))
    ring[at]=side*(root+span*u)
    ring[at+1]=tiltAt(u,side)+r*swell*(.37*sin(u*7.7-t*.58+side*.59)+side*x*.45*sin(u*4)+y*.55)
    ring[at+2]=radius+wave
    ring[at+3]=sin(a+.6*sin(u*6+t*.63))
    ring[at+4]=cos(a+.6*sin(u*6+t*.63))
   }
   ctx.strokeStyle=fog
   for(let k=0;k<strands;k++){
    const p=k/(strands-1),phase=p*3.7+t*.29+side
    const z=.89*cos(phase),v=.75*sin(phase)
    ctx.lineWidth=k%13===0?1.06:.6
    ctx.globalAlpha=(.13+.35*pow(Math.abs(2*p-1),3))*(light?.87:.8)
    ctx.beginPath()
    for(let i=0;i<=points;i++){
     const at=i*5
     const height=ring[at+1]+ring[at+2]*(z*ring[at+3]+v*ring[at+4]+(p-.5)*.44)
     ctx.lineTo(ring[at],height)
    }
    ctx.stroke()
   }
   ctx.globalAlpha=1
   const count=detail===1?motes.length:540
   for(let i=0;i<count;i++){
    const [f,p,q,d]=motes[side>0?i:motes.length-i-1]
    const u=(f+t*(.042+.046*d)+side*.37+1)%1,at=Math.floor(u*points)*5
    const phase=p*3.7+t*.29+side
    const b=ring[at+1]+ring[at+2]*(.89*cos(phase)*ring[at+3]+.75*sin(phase)*ring[at+4]+(p-.5)*.44+(q-.5)*(.085+.6*pow(d,5)))
    const len=.64+1.13*d+3*pow(d,30)
    ctx.fillStyle=color(i%5? hue:bright,(.18+d*d*.69)*Math.min(1,u*15+join*.25)*(1-u*u))
    ctx.fillRect(side*(root+span*u),b,len,.5+d*.8)
   }
  }
  // Back and front half of the same elliptical orbit. The sphere between
  // the two passes occludes the far side as the viewing angle changes.
  ctx.save()
  ctx.rotate(tilt)
  const orbit=front=>{
   const from=front?0:Math.PI
   for(let j=0;j<19;j++){
    const p=j/18,rad=r*(1.36+.69*p+power*.34+.026*sin(j*1.7+t))
    ctx.beginPath()
    ctx.ellipse(0,0,rad,rad*pitch,0,from,from+Math.PI)
    ctx.lineWidth=j===4?.88:.55
    ctx.strokeStyle=color(j%4?sea:bright,(j===4?.52:.18)*(1-p*.76)*(front?.91:.63))
    ctx.stroke()
   }
   for(let i=0;i<312;i++){
    const [u,v,q,d]=motes[i]
    const a=u*tau+t*(.5+d*.55)
    if((sin(a)>0)!==front)continue
    const radius=r*(1.34+v*.73+power*.3),sx=radius*cos(a),sy=radius*pitch*sin(a)
    ctx.fillStyle=color(q>.5?bright:sea,(.26+q*.59)*(1-v*.65))
    ctx.fillRect(sx,sy,.56+q*1.3,.56+q*.86)
   }
   for(let k=0;k<3;k++){
    const a=k*tau/3+t*(.92+k*.14)
    if((sin(a)>0)!==front)continue
    const len=r*(1.5+k*.21),sx=len*cos(a),sy=len*pitch*sin(a)
    glow(sx,sy,10,6,k===1?ice:sea,.87)
    ctx.beginPath();ctx.arc(sx,sy,1.43,0,tau);ctx.fillStyle=color(bright,1);ctx.fill()
   }
  }
  orbit(false)
  glow(0,0,r*1.9,r*1.9,ice,.34+power*.3)
  const rad=r*(1+.014*sin(t*1.22)+power*.06)
  const line=(sz,thickness,stroke,from=0,to=tau)=>{
   ctx.strokeStyle=stroke;ctx.lineWidth=thickness
   ctx.beginPath();ctx.arc(0,0,sz,from,to);ctx.stroke()
  }
  // A luminous horizon built from tightly nested arcs and grazing light.
  const edge=ctx.createLinearGradient(-r,-r*.68,r,r*.68)
  edge.addColorStop(0,color(ice,.96));edge.addColorStop(.38,color(bright,1))
  edge.addColorStop(.76,color(sea,.86));edge.addColorStop(1,color(bright,.94))
  for(let j=0;j<20;j++){
   const a=t*.36+j*.4
   line(rad+j*j*r*.00095,1.4,color(j%3?ice:sea,(.19-.0075*j)*(light?.46:1)),a,a+Math.PI*1.19)
  }
  ctx.globalCompositeOperation='source-over'
  const sphere=ctx.createRadialGradient(-rad*.23,-rad*.45,r*.08,0,0,rad)
  const hues=light?['#fbfdff','#e0eefb','#c0dcf0','#fafdff']:['#151f30','#090f1b','#101d2a','#547084']
  ;[0,.68,.94,1].forEach((at,i)=>sphere.addColorStop(at,hues[i]))
  ctx.fillStyle=sphere;ctx.beginPath();ctx.arc(0,0,rad,0,tau);ctx.fill()
  line(rad,1.45,edge)
  ctx.globalCompositeOperation=light?'source-over':'lighter'
  for(let k=0;k<2;k++){
   const angle=t*.66+k*Math.PI+.35
   const sx=rad*cos(angle),sy=rad*sin(angle)
   glow(sx,sy,rad*.51,rad*.51,k?ice:sea,light?.28:.52)
   glow(sx,sy,rad*.17,rad*.17,bright,light?.3:.74)
   line(rad+3.4,1.2,color(bright,.84),angle-.18,angle+.05)
  }
  orbit(true)
  ctx.restore()
  if(ripple<1.4){
   line(rad*(1+smooth(ripple/1.4)*2.1),1.4,color(sea,.72*(1-ripple/1.4)**2))
  }
  // Foreground enamel inlay, visually part of the VOID brand.
  ctx.save()
  ctx.globalCompositeOperation='source-over'
  ctx.translate(x*r*.18,-r*.06+y*r*.18)
  ctx.scale(r*.019,r*.019)
  ctx.beginPath();ctx.moveTo(-21,-14);ctx.lineTo(-12,-14);ctx.lineTo(0,6);ctx.lineTo(12,-14);ctx.lineTo(21,-14);ctx.lineTo(0,19);ctx.closePath()
  ctx.fillStyle=light?'#1c344b':'#edf9ff';ctx.fill()
  ctx.beginPath();ctx.moveTo(-7,-14);ctx.lineTo(7,-14);ctx.lineTo(0,-2);ctx.fillStyle=light?'#157a78':'#82efd5';ctx.fill()
  ctx.restore()
  if(performance.now()-start>10)slow++
  if(slow>9)detail=.65
 }
 function refresh(){
  cancelAnimationFrame(raf)
  raf=requestAnimationFrame(draw)
 }
 function resize(){
  width=canvas.clientWidth;height=canvas.clientHeight
  scale=Math.min(window.devicePixelRatio||1,2,Math.sqrt(1200000/(width*height||1)))
  canvas.width=Math.round(width*scale);canvas.height=Math.round(height*scale)
  refresh()
 }
 const bounds=new ResizeObserver(resize), visible=new IntersectionObserver(([entry])=>{shown=entry.isIntersecting;refresh()})
 bounds.observe(canvas);visible.observe(canvas)
 canvas.addEventListener('pointermove',onMove)
 canvas.addEventListener('pointerleave',leave)
 canvas.addEventListener('pointerdown',pulse)
 motion.addEventListener('change',refresh)
 document.addEventListener('visibilitychange',refresh)
 settings.current.refresh=refresh
 return ()=>{
  cancelAnimationFrame(raf);bounds.disconnect();visible.disconnect()
  canvas.removeEventListener('pointermove',onMove);canvas.removeEventListener('pointerleave',leave);canvas.removeEventListener('pointerdown',pulse)
  motion.removeEventListener('change',refresh);document.removeEventListener('visibilitychange',refresh)
 }
}
export const Orbit=memo(function Orbit({live,light,paused}){
 const canvas=useRef(null),settings=useRef({live,light,paused})
 useLayoutEffect(()=>drawOrbit(canvas.current,settings),[])
 useLayoutEffect(()=>{
  Object.assign(settings.current,{live,light,paused})
  settings.current.refresh?.()
 },[live,light,paused])
 return <div className="orbit" aria-hidden="true"><canvas ref={canvas}/></div>
})
