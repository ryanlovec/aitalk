import {build} from 'esbuild'
import {readFileSync,writeFileSync,existsSync} from 'node:fs'
import path from 'node:path'
const bundle=await build({
 entryPoints:['app.jsx'],bundle:true,platform:'browser',minify:true,
 target:['chrome110','safari16'],legalComments:'inline',jsx:'automatic',
 format:'iife',write:false,metafile:true,define:{'process.env.NODE_ENV':'"production"'}
})
const licenses=new Map()
for(const [name,usage] of Object.entries(bundle.metafile.outputs['app.js'].inputs)){
 if(!usage.bytesInOutput||!name.includes('node_modules/')) continue
 let dir=path.dirname(name)
 while(dir!=='.'&&!existsSync(path.join(dir,'package.json')))dir=path.dirname(dir)
 for(const file of ['LICENSE','LICENSE.md','LICENSE.txt','license']){
  if(existsSync(path.join(dir,file))){
   licenses.set(dir,readFileSync(path.join(dir,file),'utf8'))
   break
  }
 }
}
const js=bundle.outputFiles[0].text.replace(/<\/script/gi,'<\\/script')
const notices=[...licenses].map(([k,v])=>k+'\n'+v).join('\n\n').replaceAll('&','&amp;').replaceAll('<','&lt;')
const style=readFileSync('style.css','utf8')+'\n'+readFileSync('island.css','utf8')+'\n'+readFileSync('workspaces.css','utf8')
const html='<!doctype html><html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>VOID Control</title><style>'+style+'</style></head><body><div id="root"></div><template id="licenses">'+notices+'</template><script>'+js+'</script></body></html>'
writeFileSync('../desktop/index.html',html)
console.log('Embedded UI',html.length,'bytes including',licenses.size,'license notices')
