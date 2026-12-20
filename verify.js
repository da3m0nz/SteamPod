const fs=require('fs'),assert=require('assert')
let script=fs.readFileSync('index.html','utf8').split('<script>')[1]
eval(script.slice(script.indexOf('const digits'),script.indexOf('if(typeof window'))+`
assert.equal(clean('مي روم 12? @@0@@ F2'),'می‌روم ۱۲? @@0@@ F2')
let font=fs.readFileSync('Vazirmatn.ttf'),encoded=assFont(font).replaceAll('\\n','')
let bytes=[],n=0,v=0
for(let c of encoded){v=(v<<6)|(c.charCodeAt(0)-33);n+=6;if(n>=8){n-=8;bytes.push((v>>n)&255)}}
assert.deepEqual(Buffer.from(bytes),font)
assert(assText('1\\n00:00:01,000 --> 00:00:02,000\\nسلام',font).includes('Dialogue: 0,0:00:01.00,0:00:02.00'))
`)
