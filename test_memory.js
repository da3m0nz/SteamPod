const assert=require('node:assert/strict'),fs=require('fs')
const html=fs.readFileSync('index.html','utf8'),store=new Map()
let calls=0
const els={model:{value:'translategemma:4b'},groupSize:{value:'2'}}
const code=html.slice(html.indexOf('function asciiNums('),html.indexOf('async function trial('))
const api=async(op,key,body)=>op==='tmread'?store.get(key)||{}:store.set(key,JSON.parse(body.text))
async function request(_,options){
 calls++
 let {line}=JSON.parse(options.body)
 return {ok:true,json:async()=>({response:line.replaceAll('Silver Lake','دریاچه نقره').replaceAll('Coal','زغال')})}
}
const {gameMemory,chunkAt,consistent}=new Function('$','api','fetch','stop','statusText','digits','clean',code+';return {gameMemory,chunkAt,consistent}')(k=>els[k]??={},api,request,false,()=>{},String,String)
async function test(){
 const p=/\{[^}]*\}/g
 const lines=['Go to Silver Lake {Coal}','Leave Silver Lake','Coal','Get Coal {key}']
 const load=g=>gameMemory(g,lines,p,'steam')
 let m=await load('Frostpunk')
 assert.equal(m.terms.get('Silver Lake'),'دریاچه نقره')
 assert.equal(m.terms.get('coal'),'زغال‌سنگ')
 assert.equal(consistent('Get Coal','زغال‌سنگ بگیر',m),'زغال‌سنگ بگیر')
 assert.equal(consistent('Get Coal','چوب بگیر',m),null)
 const run=i=>chunkAt(i,4,n=>lines[n],p,'Frostpunk','',m)
 assert.deepEqual(await run(0),['Go to دریاچه نقره {Coal}','Leave دریاچه نقره'])
 assert.deepEqual(await run(2),['زغال‌سنگ','Get زغال‌سنگ {key}'])
 await m.save()
 const prev=calls
 m=await load('Frostpunk')
 await run(0);await run(2)
 assert.equal(calls,prev)
 assert.equal(m.size,4)
 const id=JSON.stringify(['steam','a',1,'','Coal'])
 store.set('["overrides","frostpunk"]',{dialogues:[[id,'سوخت']]})
 m=await load('Frostpunk')
 m.file='a'
 assert.deepEqual(await chunkAt(0,2,()=> 'Coal',p,'Frostpunk','',m),['زغال‌سنگ','سوخت'])
 m.file='b'
 assert.deepEqual(await chunkAt(0,2,()=> 'Coal',p,'Frostpunk','',m),['زغال‌سنگ','زغال‌سنگ'])
 assert.equal(calls,prev)
 assert.equal((await load('Another Game')).size,0)
}
test().catch(e=>{console.error(e);process.exitCode=1})
