const assert=require('assert'),fs=require('fs'),els={}
global.document={getElementById:id=>els[id]??={selectedIndex:0,replaceChildren(){}}}
global.Option=class{}
global.confirm=()=>true
let installed,cache=[]
global.fetch=async(url,o)=>{
let q=JSON.parse(o.body)
if(q.op==='fpapply')installed=JSON.parse(q.text)
if(q.op==='fpsave')cache=JSON.parse(q.text)
return {ok:true,json:async()=>q.op==='scan'?[{Name:'Frostpunk',Files:[],Backups:[],Frost:true}]:q.op==='fpread'?{stamp:'x',fonts:1,rows:[['a','City {0}'],['b','City {0}'],['c','123']]}:q.op==='fpload'?cache:q.op?{}:{response:q.line.replace('City','شهر')}}
}
eval(fs.readFileSync('index.html','utf8').split('<script>')[1].split('</script>')[0]+`
setImmediate(async()=>{await batch(false);assert.deepEqual(installed.values,['شهر {0}','شهر {0}','123']);assert.deepEqual(cache,installed.values)})
`)
