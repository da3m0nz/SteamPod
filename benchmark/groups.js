// Supply the SteamPod loopback URL (including the trailing slash) as argv[2].
const fs=require('node:fs'),path=require('node:path')
const base=process.argv[2],lines=require(process.env.FRESH?'./fresh.json':process.env.DIALOGUE?'./dialogue.json':'./lines.json').map(x=>x[0])
if(!/^http:\/\/127\.0\.0\.1:\d+\/[a-f0-9]+\/$/.test(base))throw Error('Missing local SteamPod URL')
const js=fs.readFileSync(path.join(__dirname,'../index.html'),'utf8')
const group=new Function(js.slice(js.indexOf('function asciiNums('),js.indexOf('// End shared benchmark helpers.'))+';return translateGroup')()
async function test(model,size){
 const call=async(line,count)=>{
  const r=await fetch(base+'translate',{method:'POST',body:JSON.stringify({model,line,count,benchmark:true,game:'SteamPod',context:''})})
  if(!r.ok)throw Error(await r.text())
  return r.json()
 }
 await call('Good morning.',1)
 const start=performance.now(),groups=[]
 for(let i=0;i<lines.length;i+=size){
  const input=lines.slice(i,i+size)
  const result=await group(call,input,process.env.RAW_TG?'':model)
  groups.push({input,...result})
  console.log(model,size,i,result.runs.length,result.values)
 }
 const seconds=(performance.now()-start)/1000
 let stats={model,size,seconds,groups}
 fs.writeFileSync(path.join(process.env.RESULT_DIR||'.',model.replace(':','-')+'-'+size+'.json'),JSON.stringify(stats,null,2))
 console.log('total',seconds)
}
;(async()=>{for(let size of process.argv.slice(4))await test(process.argv[3],Number(size))})()
