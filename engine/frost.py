import sys, json, re, struct, zlib, hashlib, shutil, os, io
from pathlib import Path
from arabic_reshaper import ArabicReshaper
from bidi.algorithm import get_display

def check(ok,reason='ساختار فایل بازی پشتیبانی نمی‌شود'):
    if not ok: raise ValueError(reason)

def pack(fmt,*args):return struct.pack('<'+fmt,*args)
def read(fmt,b,pos=0):return struct.unpack_from('<'+fmt,b,pos)
def digest(path):
    with path.open('rb') as f:return hashlib.file_digest(f,'sha256').hexdigest()

def nameid(name):
    b=name.encode()
    m=0x5bd1e995
    mul=lambda x:(x*m)&0xffffffff
    v=len(b)
    for i in range(0,len(b)-3,4):
        k=mul(read('I',b,i)[0])
        v=mul(v)^mul(k^(k>>24))
    if len(b)%4:v=mul(v^int.from_bytes(b[len(b)//4*4:],'little'))
    v=mul(v^(v>>13))
    return v^(v>>15)

families='baron.otf belgrad.ttf josefin.ttf josefin_alt.ttf opensans-regular.ttf playfair.ttf playfairbold.ttf playfairregular.ttf robotoslab-bold.ttf robotoslab-regular.ttf sourcesanspro-regular.ttf _system.ttf'.split()
fonts={nameid('fonts/'+n+'.binfont') for n in families}
english=nameid('english.lang')
def index(idx,dat):
    check(idx.stat().st_size<=64<<20)
    b=bytearray(idx.read_bytes())
    size=dat.stat().st_size
    check(b[:3]==b'\x00\x02\x01' and len(b)==11+29*read('Q',b,3)[0])
    records={}
    for p in range(11,len(b),29):
        k,n,u,o,f=read('IQQQB',b,p)
        check(k not in records and o+n<=size and f<=1)
        records[k]=(p,n,u,o,f)
    return b,records

def extract(dat,r):
    _,n,u,o,f=r
    check(max(n,u)<=192<<20)
    with dat.open('rb') as stream:
        stream.seek(o)
        data=stream.read(n)
    check(len(data)==n)
    if f:
        check(data[:3]==b'\x1f\x8b\x08')
        decoder=zlib.decompressobj(31)
        data=decoder.decompress(data,u+1)
        check(not decoder.unconsumed_tail and not decoder.unused_data)
    check(len(data)==u)
    return data

def parse(b):
    size,count=read('II',b)
    check(size+4==len(b) and count<500000)
    pos=8
    rows=[]
    for _ in range(count):
        n,=read('H',b,pos)
        key=b[pos+2:pos+2+n]
        pos+=2+n
        n,=read('H',b,pos)
        text=b[pos+2:pos+2+n*2].decode('utf-16le')
        pos+=2+2*n
        rows.append((key,text))
    check(pos==len(b))
    return rows

def encode(rows):
    buf=io.BytesIO()
    buf.write(pack('I',len(rows)))
    for k,v in rows:
        raw=v.encode('utf-16le')
        buf.write(pack('H',len(k))+k+pack('H',len(raw)//2)+raw)
    return pack('I',buf.tell())+buf.getvalue()

def font(data):
    magic,version,count=read('III',data)
    check((magic,version)==(0x23f20ae4,9) and 0<count<254,'نسخهٔ فونت بازی سازگار نیست')
    start=12+count*4
    end=start+16384*sum(read(str(count)+'I',data,12))
    n,=read('I',data,end)
    check(end+4+n*32+12==len(data))
    extra=zlib.decompress(Path(__file__).with_name('vazir.z').read_bytes())
    height,m=read('II',extra)
    cut=8+16384*height
    check(len(extra)==cut+m*32)
    glyphs={}
    for block,page in [(data[end+4:-12],None),(extra[cut:],count)]:
        for i in range(0,len(block),32):
            row=block[i:i+32]
            glyphs[read('H',row,28)[0]]=row if page is None else row[:30]+bytes([page,0])
    return (data[:8]+pack('I',count+1)+data[12:start]+pack('I',height)+data[start:end]+extra[8:cut]+
            pack('I',len(glyphs))+b''.join(glyphs[k] for k in sorted(glyphs))+data[-12:])

shape=ArabicReshaper(configuration={'support_ligatures':False,'delete_harakat':True})
token=re.compile(r'<[^<>\n]+>|\{[^{}\n]*\}|\[[^\]\n]+\]|%(?:\d+\$)?[-+.\d]*[A-Za-z%]|\\[nrt]|\r\n|[\r\n\t]|\$\w+\$|&\w+;')
def visual(s):
    if not re.search('[آ-ی]',s):return s
    items=[]
    def marker(m):
        items.append(m.group())
        return chr(0xe000+len(items)-1)
    parts=re.split(r'(\r\n|[\r\n\t]|\\n|<[^<>\n]+>)',s)
    for i in range(0,len(parts),2):
        t=token.sub(marker,parts[i])
        if re.search('[آ-ی]',t):
            t=get_display(shape.reshape(t).replace('\u200c',''),base_dir='R')
            parts[i]=re.sub('[\ue000-\uf8ff]',lambda m:items[ord(m.group())-0xe000],t)
    result=''.join(parts)
    check(sorted(token.findall(s))==sorted(token.findall(result)),'خطا در حفظ نشانه‌های متن')
    return result

def stage(idx,dat,edits,target):
    b,records=index(idx,dat)
    out=target/dat.name
    shutil.copyfile(dat,out)
    expected={}
    with out.open('ab') as f:
        for key,raw in edits.items() if isinstance(edits,dict) else edits:
            expected[key]=hashlib.sha256(raw).digest()
            start=f.tell()
            gz=zlib.compress(raw,6,wbits=31)[:-8]
            f.write(gz)
            p=records[key][0]
            b[p:p+29]=pack('IQQQB',key,len(gz),len(raw),start,1)
    i=target/idx.name
    i.write_bytes(b)
    _,new=index(i,out)
    for key,h in expected.items():check(hashlib.sha256(extract(out,new[key])).digest()==h)

def archives(root):
    paths={}
    for p in root.rglob('*.idx'):
        if p.stem.lower() in ('localizations','common'):
            check(p.resolve().is_relative_to(root) and p.stem.lower() not in paths)
            dat=p.with_suffix('.dat')
            check(dat.is_file() and dat.resolve().is_relative_to(root))
            paths[p.stem.lower()]=(p,dat)
    check(len(paths)==2,'آرشیوهای common و localizations پیدا نشدند')
    return paths

def restore(root):
    folder=root/'.steampod-frost'
    manifest=json.loads((folder/'manifest.json').read_text())
    todo=[]
    for rel,(old,new) in manifest.items():
        p=root/rel
        check(p.resolve().is_relative_to(root) and p.name.lower() in ('common.idx','common.dat','localizations.idx','localizations.dat'))
        backup=folder/(p.name+'.bak')
        if p.exists() and digest(p)==old:continue
        check(backup.is_file() and digest(backup)==old and (not p.exists() or digest(p)==new),'فایل‌ها بعد از نصب تغییر کرده‌اند. بازگردانی متوقف شد')
        todo.append((backup,p))
    for backup,p in todo:os.replace(backup,p)
    (folder/'manifest.json').unlink()
    (folder/'translation.json').unlink(missing_ok=True)
    folder.rmdir()
    return {'restored':True}


def revise(root,folder,op,q,invoke,inputs):
    """Rebuild from originals in a sandbox and retain the original backups."""
    import tempfile
    fp=op.startswith('fp')
    inventory=folder/('manifest.json' if fp else 'inventory.json')
    receipt=folder/'translation.json'
    check(folder.resolve()==folder and inventory.resolve()==inventory and receipt.resolve()==receipt)
    original=inventory.read_bytes()
    meta=json.loads(original)
    items=[[rel,*v] for rel,v in meta.items()] if fp else meta
    sources={}
    for i,(rel,old,new) in enumerate(items):
        p=root/rel
        check(p.resolve()==p and p.is_relative_to(root) and '..' not in Path(rel).parts)
        if fp:check(p.name.lower() in ('common.idx','common.dat','localizations.idx','localizations.dat'))
        elif old:check(p.suffix.lower() in ('.assets','.bundle','.unity3d'))
        else:check(p.name=='SteamPod_P.pak' and p.parent.name=='~mods')
        check(digest(p)==new,'فایل بازی تغییر کرده است. ویرایش متوقف شد.')
        if old:
            bak=folder/(p.name+'.bak' if fp else f'{i}.bak')
            check(bak.resolve()==bak and digest(bak)==old,'پشتیبان معتبر نیست.')
            sources[p]=bak
    previous=receipt.read_bytes() if receipt.exists() else None
    tracked=json.loads(previous) if previous else {}
    with tempfile.TemporaryDirectory(dir=root,prefix='.steampod-edit-') as tmp:
        stage=Path(tmp)/'game'
        stage.mkdir()
        for p in (sources if fp else inputs()):
            check(p.resolve()==p and p.is_relative_to(root))
            dest=stage/p.relative_to(root)
            dest.parent.mkdir(parents=True,exist_ok=True)
            src=sources.get(p,p)
            try:os.link(src,dest)
            except OSError:shutil.copyfile(src,dest)
        prefix='fp' if fp else 'arc'
        if op.endswith('read'):
            info=invoke(stage,prefix+'read',{})
            info.update(tracked)
            info['revision']=hashlib.sha256(original).hexdigest()
            return info
        check(q['revision']==hashlib.sha256(original).hexdigest())
        invoke(stage,prefix+'apply',q)
        staged=json.loads((stage/folder.name/inventory.name).read_bytes())
        rebuilt={k:v[1] for k,v in staged.items()} if fp else {k:v for k,_,v in staged}
        check(set(rebuilt)=={x[0] for x in items})
        moved=[]
        try:
            for i,(rel,old,new) in enumerate(items):
                p=root/rel
                check(digest(p)==new and digest(stage/rel)==rebuilt[rel])
                if rebuilt[rel]==new:continue
                saved=Path(tmp)/str(i)
                os.replace(p,saved)
                moved.append((saved,p))
                os.replace(stage/rel,p)
                if fp:meta[rel][1]=rebuilt[rel]
                else:meta[i][2]=rebuilt[rel]
            check(inventory.read_bytes()==original)
            updated=Path(tmp)/'inventory'
            updated.write_text(json.dumps(meta),'utf-8')
            if q.get('cache'):
                note=Path(tmp)/'cache'
                note.write_text(json.dumps({'cache':q['cache']}),'utf-8')
                os.replace(note,receipt)
            os.replace(updated,inventory)
        except Exception:
            for saved,p in reversed(moved):os.replace(saved,p)
            if previous is None:receipt.unlink(missing_ok=True)
            else:receipt.write_bytes(previous)
            raise
    return {'updated':len(moved)}

def run(root,op,q):
    root=root.resolve()
    folder=root/'.steampod-frost'
    check(not folder.is_symlink() and folder.resolve().is_relative_to(root))
    if op in ('fpeditread','fpeditwrite'):return revise(root,folder,op,q,run,None)
    if op=='fpundo':return restore(root)
    check(not folder.exists(),'ابتدا نسخهٔ قبلی را بازگردان')
    paths=archives(root)
    idx,dat=paths['localizations']
    _,records=index(idx,dat)
    check(english in records,'english.lang در آرشیو پیدا نشد')
    raw=extract(dat,records[english])
    rows=parse(raw)
    check(encode(rows)==raw and len(rows)>0)
    ci,cd=paths['common']
    _,records=index(ci,cd)
    keys=fonts.intersection(records)
    check(keys,'فونت‌های شناخته‌شده پیدا نشدند')
    stamp=hashlib.sha256(raw+idx.read_bytes()+ci.read_bytes()).hexdigest()
    if op=='fpread':
        for k in keys:font(extract(cd,records[k]))
        return dict(stamp=stamp,rows=[[k.decode(errors='replace'),s] for k,s in rows],fonts=len(keys))
    check(op=='fpapply' and q['stamp']==stamp and len(rows)==len(q['values']))
    edited=[]
    for (k,s),v in zip(rows,q['values']):
        check(isinstance(v,str) and token.findall(s)==token.findall(v) and (v or not s),'نشانه‌های متن تغییر کرده‌اند')
        edited.append((k,visual(v) if v!=s else s))
    lang=encode(edited)
    check(parse(lang)==edited and raw!=lang)
    import tempfile
    with tempfile.TemporaryDirectory(dir=root) as tmp:
        tmp=Path(tmp)
        files=[idx,dat,ci,cd]
        original={p:digest(p) for p in files}
        stage(idx,dat,{english:lang},tmp)
        stage(ci,cd,((k,font(extract(cd,records[k]))) for k in keys),tmp)
        manifest={str(p.relative_to(root)):[original[p],digest(tmp/p.name)] for p in files}
        check(all(original[p]==digest(p) for p in files))
        folder.mkdir()
        (folder/'manifest.json').write_text(json.dumps(manifest))
        try:
            if q.get('cache'):(folder/'translation.json').write_text(json.dumps({'cache':q['cache']}))
            for p in files:
                os.replace(p,folder/(p.name+'.bak'))
                os.replace(tmp/p.name,p)
        except Exception:
            restore(root)
            raise
    return dict(installed=len(rows),fonts=len(keys))

if __name__=='__main__':
    try:result=run(Path(sys.argv[1]),sys.argv[2],json.load(sys.stdin.buffer))
    except Exception as e:result={'error':str(e) or type(e).__name__}
    print(json.dumps(result))
