const assert=require('node:assert/strict'),html=require('fs').readFileSync('index.html','utf8')
for(const id of ['dialogueEditor','dialogueQuery','editDialogues','dialogueList','saveDialogue'])assert(html.includes('id='+id))
const snippet=html.match(/function asciiNums.*/)[0]+'\n'+html.match(/const fpTokens=.*/)[0]+'\n'+html.match(/const tokens=.*/)[0]+'\n'+html.match(/function termKey.*/)[0]+'\n'+html.slice(html.indexOf('const resourceTokens='),html.indexOf('async function openDialogues('))
const files=['a','b'].map(file=>({kind:'steam',file,hash:'current',lines:['Hello {n}'],values:['سلام {n}']}))
const installed=new Map(files.map(f=>[f.file,f.values]))
let fault=true,prefs={}
async function api(op,file,data){
 if(op==='tmwrite'){prefs=data.text;return}
 assert.equal(op,'editwrite')
 if(fault&&file==='b')throw Error('stale')
 installed.set(file,data.values)
 return {hash:'new'}
}
const {dialogueRows,dialogueSearch,writeDialogues,checkDialogue}=new Function('api','digits',snippet+';return {dialogueRows,dialogueSearch,writeDialogues,checkDialogue}')(api,String)
async function test(){
 assert.equal(dialogueSearch('مي‌كنم ۲'),dialogueSearch('می کنم 2'))
 assert.equal(dialogueSearch('WingsPan'),'wingspan')
 const rows=dialogueRows(files)
 assert(checkDialogue(rows[0],'درود'))
 assert(checkDialogue(rows[0],'درود {n} 3'))
 assert(!checkDialogue(rows[0],'درود {n}'))
 const book={records:[],id:'demo',prefs:{terms:[['hello','سلام']]}}
 const draft=new Map([[rows[0].id,'درود {n}'],[rows[1].id,'سلام به {n}']])
 await assert.rejects(writeDialogues(book,files,rows,draft),/stale/)
 assert.deepEqual(installed.get('a'),files[0].values)
 assert.deepEqual(JSON.parse(prefs),book.prefs)
 fault=false
 draft.delete(rows[1].id)
 await writeDialogues(book,files,rows,draft)
 assert.deepEqual(installed.get('a'),['درود {n}'])
 assert.deepEqual(installed.get('b'),['سلام {n}'])
 assert.deepEqual(JSON.parse(prefs).dialogues,[...draft])
 assert.deepEqual(JSON.parse(prefs).terms,book.prefs.terms)
}
test().catch(e=>{console.error(e);process.exitCode=1})
