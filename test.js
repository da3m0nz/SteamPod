const assert=require('assert'),fs=require('fs'),els={}
global.document={getElementById:id=>els[id]??={selectedIndex:0,replaceChildren(){}}}
global.Option=class{}
global.confirm=()=>true
global.DataTransfer=class{files=[];items={add:f=>this.files.push(f)}}
let done=[]
global.fetch=async(url,o)=>{
let q=JSON.parse(o.body)
let text='1\r\n00:00:00,000 --> 00:00:02,000\r\n<i>Hey</i> {name} %s\r\n'
if(q.op=='apply'){assert.deepEqual(q.values,['<i>سلام</i> {name} %s']);done.push(q.file)}
return {ok:true,json:async()=>q.op=='scan'?[{Name:'Game',Files:['English/a.srt','en.vtt'],Backups:[]}]:q.op=='read'?{lines:['<i>Hey</i> {name} %s'],hash:'test'}:q.op?{}:{response:q.line.replace('Hey','سلام')}}
}
eval(fs.readFileSync('index.html','utf8').split('<script>')[1].split('</script>')[0]+`
setImmediate(async()=>{await batch(false);console.log($('report').textContent);assert.equal(done.length,2)})
`)
