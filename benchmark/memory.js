// Use an isolated LOCALAPPDATA and a running SteamPod loopback URL.
const fs=require('node:fs'),path=require('node:path')
const js=fs.readFileSync(path.join(__dirname,'../index.html'),'utf8')
const base=process.argv[2], lines=require('./terms.json').map(r=>r[0])
if(!/^http:\/\/127\.0\.0\.1:\d+\/[a-f0-9]+\/$/.test(base))throw Error('Missing local SteamPod URL')
const out=process.env.RESULT_DIR||'.',model='translategemma:4b',game='Frostpunk'
const elements={model:{value:model},groupSize:{value:'2'}}
let calls=0
async function send(url,options){
 if(url==='translate'){
  calls++
  options.body=JSON.stringify({...JSON.parse(options.body),benchmark:true})
 }
 return fetch(base+url,options)
}
const code=js.slice(js.indexOf('function asciiNums('),js.indexOf('async function trial('))+js.slice(js.indexOf('async function api('),js.indexOf('function compatibility('))+js.match(/const resourceTokens=.*/)[0]+';return {chunkAt,gameMemory,resourceTokens}'
const {chunkAt,gameMemory,resourceTokens}=new Function('$','fetch','stop','statusText','digits','clean',code)(k=>elements[k]??={},send,false,()=>{},String,new Function('digits',js.slice(js.indexOf('function clean('),js.indexOf('function preview('))+';return clean')(String))
async function run(name){
 calls=0
 const start=performance.now()
 const m=name==='baseline'?new Map():await gameMemory(game,lines,resourceTokens,process.env.TM_KEY||'test')
 const hits=m.size,values=[]
 while(values.length<lines.length){
  const group=await chunkAt(values.length,lines.length,i=>lines[i],resourceTokens,game,'',m)
  console.log(group)
  values.push(...group)
 }
 await m.save?.()
 const data={name,seconds:(performance.now()-start)/1000,calls,hits,values,terms:[...m.terms||[]]}
 fs.writeFileSync(path.join(out,name+'.json'),JSON.stringify(data,null,2))
 console.log(name,data.seconds,calls,hits)
}
;(async()=>{
 await (await send('translate',{method:'POST',body:JSON.stringify({model,line:'Good morning.',count:1})})).json()
 for(const mode of process.argv.slice(3))await run(mode)
})()
