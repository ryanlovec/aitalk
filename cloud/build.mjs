import {mkdirSync,copyFileSync} from 'node:fs';
import worker from './worker/index.js';
if(typeof worker.fetch!=='function') throw Error('Missing worker');
mkdirSync('dist/server',{recursive:true});
mkdirSync('dist/.openai',{recursive:true});
copyFileSync('worker/index.js','dist/server/index.js');
copyFileSync('.openai/hosting.json','dist/.openai/hosting.json');
import {cpSync} from 'node:fs';cpSync('drizzle','dist/.openai/drizzle',{recursive:true});
