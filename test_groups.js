const fs=require('fs'),assert=require('node:assert/strict')
const js=fs.readFileSync('index.html','utf8')
const block=js.slice(js.indexOf('function asciiNums('),js.indexOf('async function trial('))
const {translateGroup,chunkAt}=new Function('$','fetch','clean',block+';return {translateGroup,chunkAt}')(
 id=>({value:id==='groupSize'?'4':'translategemma:4b'}),
 async (_,o)=>({ok:true,json:async()=>({response:JSON.parse(o.body).line.replace(/Take/g,'بگیر')})}),v=>v)
async function tests(){
 let calls=0
 const items=['One @@0@@','Two 12','Three','Four']
 const first=await translateGroup(async(line,count)=>{
  calls++
  if(count===4)return {response:'۱. یک @@۰@@\n۲. دو ۱۳\n۳. سه\n۴. چهار'}
  assert.equal(line,'Two 12')
  return {response:'دو ۱۲'}
 },items)
 assert.equal(calls,2)
 assert.deepEqual(first.values,['یک @@0@@','دو ۱۲','سه','چهار'])
 for(let bad of ['1. A\n3. B','2. B\n1. A','1. A','A\nB','1. A\n2. B\n3. C']){
  let r=await translateGroup(async(s,n)=>({response:n===2?bad:s}),['One','Two'])
  assert.equal(r.runs.length,3)
  assert.deepEqual(r.values,['One','Two'])
 }
 let r=await translateGroup(async()=>({response:'1. A\n2. B',done_reason:'length'}),['A','B'])
 assert.deepEqual(r.values,[null,null])
 let source=['Take {coin}','Take {coin}','123','Take {wood}']
 let out=await chunkAt(0,4,i=>source[i],/\{[^}]+\}/g,'','',new Map())
 assert.deepEqual(out,['بگیر {coin}','بگیر {coin}','123','بگیر {wood}'])
}
tests().catch(e=>{console.error(e);process.exitCode=1})

assert.match(js,/<option selected>translategemma:4b/)
assert.match(js,/<option value=2 selected>/)
const {spokenFa,commandFa}=new Function(block+';return {spokenFa,commandFa}')()
assert.equal(spokenFa('If you cannot, do not.','اگر نمی‌توانید، این کار را نکنید.'),'اگه نمی‌توانید، این کار رو نکنین.')
assert.equal(spokenFa('We cannot','نمی‌توانیم @@0@@ را رها کنیم.'),'نمی‌توانیم @@0@@ را رها کنیم.')
assert.equal(spokenFa('We cannot leave @@0@@','نمی‌توانیم @@0@@ را رها کنیم.'),'نمی‌تونیم @@0@@ رو رها کنیم.')
assert.equal(commandFa("Don't hold @@0@@ to heal @@1@@."),null)
assert.equal(commandFa('Hold @@0@@ to heal @@1@@.'),'@@0@@ رو نگه دار تا @@1@@ رو درمان کنی.')
assert.equal(commandFa('Spend @@0@@ to repair @@1@@.'),'@@0@@ خرج کن تا @@1@@ تعمیر بشه.')
assert.equal(commandFa('Spend @@0@@ to repair @@1@@ later.'),null)
