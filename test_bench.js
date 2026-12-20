const fs=require('fs'),assert=require('assert')
let els={},samples=JSON.parse(fs.readFileSync('benchmark/lines.json'))
const node=()=>({children:[],value:'100000',append(...a){this.children.push(...a)},replaceChildren(){this.children=[]}})
global.document={getElementById:id=>els[id]??=node(),createElement:node}
global.Option=class{}
let pulls=0
global.fetch=async(url,opts)=>{
 let q=opts?JSON.parse(opts.body):{}
 if(url==='setup'&&q.start)pulls++
 return {ok:true,json:async()=>({
 hardware:{RAM:32,GPU:{Name:'GTX 1050 Ti',MiB:4096},Suggested:'qwen3:4b-instruct'},
 samples,steam:[],setup:{State:q.model==='qwen3:8b'?'model':'ready'},translate:{response:q.line}
 }[url])}
}
eval(fs.readFileSync('index.html','utf8').split('<script>')[1].split('</script>')[0]+`
setImmediate(async()=>{
 $('model').value='translategemma:4b'
 await loadHardware()
 assert.equal(recommended,'qwen3:4b-instruct')
 assert.equal($('model').value,'translategemma:4b')
 await benchmark()
 assert.equal(results.length,3)
 assert(results.every(r=>r.ok===12&&r.rate>0))
 assert.equal(pulls,0)
 assert.equal($('rates').children.length,3)
 assert(!testing)
})
`)
