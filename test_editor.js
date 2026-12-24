const assert=require('node:assert/strict'),fs=require('node:fs')
const html=fs.readFileSync('index.html','utf8')
const store=new Map(),fields={model:{options:[{value:'translategemma:4b'}]}}
const key=JSON.stringify(['steam','wingspan','translategemma:4b',2])
const initial={terms:[['nectar','شهد']],entries:[['Get nectar {n}','شهد بگیر {n}'],['Other','شهد']]}
store.set(key,initial)
let installed=initial.entries.map(r=>r[1]),failed=false
async function api(op,k,data){
 if(op==='tmread')return store.get(k)||{}
 if(op==='tmwrite'){store.set(k,JSON.parse(data.text));return}
 if(op==='editread')return {lines:initial.entries.map(r=>r[0]),values:installed,hash:'test'}
 if(op==='editwrite'){
  if(failed&&k==='second')throw Error('conflict')
  installed=data.values
  return {hash:'updated'}
 }
 throw Error(op)
}
const code=html.slice(html.indexOf('const fpTokens='),html.indexOf('\n',html.indexOf('const fpTokens=')))+'\n'+html.slice(html.indexOf('function termRewriter('),html.indexOf('async function openTerms('))+html.match(/const resourceTokens=.*/)[0]
const {loadBook,commitBook,termRewriter}=new Function('$','api','digits','source',code+';return {loadBook,commitBook,termRewriter}')(k=>fields[k]??={},api,String,null)
async function test(){
 const change=termRewriter('coal','زغال‌سنگ','زغال',new Map([['coal','زغال‌سنگ'],['coal mine','معدن زغال‌سنگ']]))
 const pat=/\{[^}]+\}/g
 assert.equal(change('Coal and Coal {Coal}','زغال‌سنگ و زغال‌سنگ {Coal}',pat),'زغال و زغال {Coal}')
 assert.equal(change('Coal Mine','معدن زغال‌سنگ',pat),'معدن زغال‌سنگ')
 assert.throws(()=>change('Coal','زغال‌سنگ و زغال‌سنگ',pat))
 const game={Backups:['first','second']}
 failed=true
 await assert.rejects(commitBook(await loadBook('Wingspan'),game,'nectar','عصاره'),/conflict/)
 assert.deepEqual(store.get(key),initial)
 assert.equal(installed[0],'شهد بگیر {n}')
 failed=false
 await commitBook(await loadBook('Wingspan'),game,'nectar','عصاره')
 assert.deepEqual(installed,['عصاره بگیر {n}','شهد'])
 assert.equal(store.get(key).entries[0][1],installed[0])
 assert.equal((await loadBook('Wingspan')).terms.get('nectar'),'عصاره')
 assert.equal((await loadBook('Another')).terms.size,0)
}
test().catch(e=>{console.error(e);process.exitCode=1})
