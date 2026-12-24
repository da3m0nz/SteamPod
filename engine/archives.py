"""SteamPod archive adapters. Read inventory first, stage edits and re-open before install."""
import csv, hashlib, io, json, os, re, struct, subprocess, sys, tempfile, gc
from pathlib import Path
from frost import revise, check, visual, token, digest

HERE=Path(__file__).resolve().parent
if os.name=='nt':sys.path.insert(0,str(HERE/'readers'))
FONT=(HERE/'Vazirmatn.ttf').read_bytes()
REPAK=HERE/'repak.exe'
MAGIC=bytes.fromhex('0e147475674a03fc4a15909dc3377f1b')
PATCH='SteamPod_P.pak'
BACKUP='.steampod-archives'
latin=re.compile('[a-z]',re.I)
en=re.compile(r'(?i)(?:^|[^a-z])(?:english|eng|en|enus|engb)(?:$|[^a-z])')
fontname=re.compile(r'(?i)arial|roboto|opensans|montserrat|notosans|lato|regular|medium|bold|display|body|titl|light|mainfont|default|semibold|condensed|biryani|ruda|baskerville|playfair|brandon|garamond')
def face(name,raw):
    return (raw[:4] in (b'\x00\x01\x00\x00',b'OTTO') and fontname.search(name)
            and not re.search('symbol|emoji|icon|awesome|dingbat|cjk|chinese|japan|korea|arabic',name,re.I))

class Catalog:
    def __init__(self,kind,values=None):
        self.kind=kind
        self.values=values
        self.rows=[]
        self.faces=[]
        self.inputs={}
        self.skipped=0
    def translate(self,key,text):
        if not isinstance(text,str) or not latin.search(token.sub('',text)) or len(text)>16000 or '://' in text:return text
        n=len(self.rows)
        self.rows.append([key,text])
        if self.values is None:return text
        check(n<len(self.values))
        v=self.values[n]
        check(isinstance(v,str) and v.strip() and token.findall(text)==token.findall(v),'نشانه‌های ترجمه تغییر کرده‌اند.')
        # Slate uses logical Unicode. Legacy Unity text is rendered in visual order.
        if self.kind=='unity':return visual(v) if v!=text else v
        return re.sub(r'(?m)^(?=[^\r\n]*[آ-ی])','\u200f',v) if v!=text else v
    def stamp(self):
        return hashlib.sha256(json.dumps([self.kind,self.rows,self.faces,self.inputs],sort_keys=True).encode()).hexdigest()

def locres(data,cat):
    check(data[:16]==MAGIC and data[16] in (1,2,3),'نسخهٔ LocRes پشتیبانی نمی‌شود.')
    version=data[16]
    pos=struct.unpack_from('<q',data,17)[0]
    check(25<=pos<=len(data)-4)
    count=struct.unpack_from('<i',data,pos)[0]
    check(0<count<=500000)
    pos+=4
    result=bytearray(data[:pos])
    for i in range(count):
        start=pos
        size=struct.unpack_from('<i',data,pos)[0]
        pos+=4
        end=pos+(size if size>=0 else -size*2)
        check(end<=len(data))
        text=data[pos:end].decode('utf-16le' if size<0 else 'utf-8')
        check(not size or text.endswith('\0'))
        text=text[:-1]
        value=cat.translate('LocRes/'+str(i),text)
        if value==text:result.extend(data[start:end])
        else:
            raw=(value+'\0').encode('utf-16le')
            result.extend(struct.pack('<i',-len(raw)//2)+raw)
        pos=end
        if version>1:
            result.extend(data[pos:pos+4])
            pos+=4
    check(pos==len(data))
    return bytes(result)

def pak(*args):
    proc=subprocess.run([str(REPAK),*map(str,args)],cwd=HERE,capture_output=True,timeout=240)
    check(proc.returncode==0,'خواندن بستهٔ Unreal ممکن نیست. بستهٔ محافظت‌شده یا فشرده‌سازی ناسازگار پشتیبانی نمی‌شود.')
    return proc.stdout

def ue(root,cat,tmp):
    files={}
    parent=None
    for p in candidates(root,{'.pak','.locres','.ttf','.otf','.ufont'}):
        if p.suffix.lower()=='.pak':
            if p.parent.name.lower()!='paks':continue
            try:names=pak('list',p).decode('utf-8').splitlines()
            except (ValueError,UnicodeError):cat.skipped+=1;continue
        else:
            names=[p.relative_to(root).as_posix()]
        for name in names:
            name=name.replace('\\','/')
            if not re.fullmatch(r'[\w .()/+\-]+',name) or any(not x or x in ('.','..') or x.endswith(('.',' ')) for x in name.split('/')):continue
            low=name.lower()
            if '/content/' not in low or '/editor/' in low:continue
            if low.startswith('engine/') and not low.startswith('engine/content/slate/fonts/roboto'):continue
            if low.endswith('.locres') and re.search('/localization/.*/en(?:[-_](?:us|gb))?/',low):pass
            elif low.endswith(('.ttf','.otf','.ufont')) and '/font' in low and fontname.search(Path(name).stem):pass
            else:continue
            ispak=p.suffix.lower()=='.pak'
            dest=p.parent if ispak else root.joinpath(*name.split('/')[:low.split('/').index('content')+1])/'Paks'
            if parent and parent!=dest:continue
            parent=dest
            # Unreal patch archives have priority over the original archive.
            rank=(not ispak,p.stem.lower().endswith('_p'),p.name.lower())
            if low not in files or rank>files[low][0]:files[low]=(rank,p,name)
    check(files,'فایل LocRes یا فونت سازگار پیدا نشد. IoStore و بسته‌های محافظت‌شده قابل پردازش نیستند.')
    check(parent.is_dir() and parent.resolve().is_relative_to(root))
    mods=parent/'~mods'
    check(not mods.is_symlink() and mods.resolve().is_relative_to(root))
    target=mods/PATCH
    check(not target.exists(),'بستهٔ قبلی هنوز موجود است.')
    expected={}
    for _,p,name in sorted(files.values()):
        raw=pak('get',p,name) if p.suffix.lower()=='.pak' else p.read_bytes()
        cat.inputs[name]=hashlib.sha256(raw).hexdigest()
        if name.lower().endswith('.locres'):
            new=locres(raw,cat)
            if tmp:locres(new,Catalog('ue'))
        elif face(Path(name).stem,raw):
            cat.faces.append(name)
            new=FONT
        else:continue
        if tmp:
            f=tmp/'content'/name
            check(f.resolve().is_relative_to(tmp/'content'))
            f.parent.mkdir(parents=True,exist_ok=True)
            f.write_bytes(new)
            expected[name]=hashlib.sha256(new).digest()
    if not tmp:return {}
    out=tmp/'new.pak'
    pak('pack','--version','V11',tmp/'content',out)
    for name,h in expected.items():check(hashlib.sha256(pak('get',out,name)).digest()==h)
    return {target:out}

def candidates(root,exts):
    for folder,dirs,names in os.walk(root):
        dirs[:]=sorted(n for n in dirs if not n.lower().startswith(('.steampod','~mods')) and not (Path(folder)/n).is_symlink() and (Path(folder)/n).resolve().is_relative_to(root))
        for f in sorted(names):
            p=Path(folder)/f
            if p.suffix.lower() in exts and not p.is_symlink() and p.resolve().is_relative_to(root):yield p

def table(name,text,cat):
    body=text.lstrip('\ufeff')
    prefix=text[:len(text)-len(body)]
    if body.lstrip().startswith('{') and en.search(name):
        try:obj=json.loads(body)
        except ValueError:return text
        if not isinstance(obj,dict):return text
        for k,v in obj.items():
            if k.lower() not in ('id','key','language','locale','font','path','code','author','version') and isinstance(v,str):
                obj[k]=cat.translate(k,v)
        return prefix+json.dumps(obj,ensure_ascii=False) if cat.values is not None else text
    if not re.search('lang|translat|locali|dialog|strings|texts|i18n|birds|cards|tutorial',name,re.I):return text
    for sep in (',','\t',';'):
        try:rows=list(csv.reader(io.StringIO(body,newline=''),delimiter=sep,strict=True))
        except csv.Error:continue
        if len(rows)<2 or len(rows[0])<2:continue
        cols=[i for i,h in enumerate(rows[0]) if i and h.lower().strip() in ('english','en','en-us','en_us','english [en]','english (en)')]
        if len(cols)!=1 or any(r and len(r)!=len(rows[0]) for r in rows):continue
        i=cols[0]
        for r in rows[1:]:
            if r:r[i]=cat.translate(r[0],r[i])
        if cat.values is None:return text
        out=io.StringIO(newline='')
        csv.writer(out,delimiter=sep,lineterminator='\r\n' if '\r\n' in body else '\n').writerows(rows)
        return prefix+out.getvalue()
    return text

def mono(t,cat):
    locale=t.get('m_LocaleId',{})
    if isinstance(locale,dict) and re.fullmatch('en(?:[-_](?:US|GB))?',str(locale.get('m_Code','')),re.I):
        for r in t.get('m_TableData',[]):
            if isinstance(r,dict) and 'm_Localized' in r:
                r['m_Localized']=cat.translate(str(r.get('m_Id','')),r['m_Localized'])
    src=t.get('mSource',t)
    if not isinstance(src,dict):return
    for i,l in enumerate(src.get('mLanguages',[]) or []):
        if not isinstance(l,dict) or str(l.get('Code','')).lower() not in ('en','en-us','en-gb'):continue
        for term in src.get('mTerms',[]):
            if term.get('TermType',0)!=0:continue
            arr=term.get('Languages',[])
            if len(arr)>i:arr[i]=cat.translate(str(term.get('Term','')),arr[i])

def unity(root,cat,tmp):
    import UnityPy
    replacements={}
    for p in candidates(root,{'.assets','.bundle','.unity3d'}):
        if p.stat().st_size>768<<20:cat.skipped+=1;continue
        try:
            env=UnityPy.load(p.read_bytes())
            objects=env.objects
        except Exception:cat.skipped+=1;continue
        updates={}
        for obj in objects:
            kind=obj.type.name
            if kind not in ('TextAsset','MonoBehaviour','Font'):continue
            try:t=obj.read_typetree()
            except Exception:cat.skipped+=1;continue
            name=t.get('m_Name','')
            before=len(cat.rows)+len(cat.faces)
            if kind=='TextAsset' and isinstance(t.get('m_Script'),str):
                t['m_Script']=table(name,t['m_Script'],cat)
            elif kind=='MonoBehaviour':mono(t,cat)
            elif kind=='Font' and face(name,bytes(t.get('m_FontData') or [])):
                cat.faces.append(name)
                t['m_FontData']=list(FONT)
            if len(cat.rows)+len(cat.faces)==before:continue
            ident=(obj.assets_file.name,obj.path_id)
            updates[ident]=t
            if tmp:obj.save_typetree(t)
        if updates:
            cat.inputs[str(p.relative_to(root))]=digest(p)
            if tmp:
                new=tmp/(str(len(replacements))+'.assets')
                file=next(iter(env.files.values()))
                new.write_bytes(file.save(packer='original') if hasattr(file,'files') and p.suffix.lower()!='.assets' else file.save())
                reread=UnityPy.load(new.read_bytes())
                check(len(reread.objects)==len(objects))
                # Standalone serialized files can receive a different in-memory name.
                single=len(env.assets)==1
                for obj in reread.objects:
                    k=(next(iter(updates))[0] if single else obj.assets_file.name,obj.path_id)
                    if k in updates:
                        wanted=updates.pop(k)
                        actual=obj.read_typetree()
                        if obj.type.name=='Font':check(bytes(actual['m_FontData'])==FONT)
                        else:check(actual==wanted,'بازخوانی فایل Unity با ترجمه مطابقت ندارد.')
                check(not updates)
                replacements[p]=new
                del reread
        del env,objects
        gc.collect()
    return replacements

def restore_archive(root):
    folder=root/BACKUP
    manifest=folder/'inventory.json'
    check(folder.resolve()==folder and manifest.resolve()==manifest)
    changes=json.loads(manifest.read_text('utf-8'))
    todo=[]
    for i,(rel,old,new) in enumerate(changes):
        p=root/rel
        check(p.resolve()==p and p.is_relative_to(root) and '..' not in Path(rel).parts)
        if old:
            check(p.suffix.lower() in ('.assets','.bundle','.unity3d'))
            if p.exists() and digest(p)==old:continue
            bak=folder/f'{i}.bak'
            check(bak.resolve()==bak and digest(bak)==old,'پشتیبان ناقص است.')
        else:
            check(p.name==PATCH and p.parent.name=='~mods')
            if not p.exists():continue
            bak=None
        check(not p.exists() or digest(p)==new,'فایل بازی تغییر کرده است. بازگردانی متوقف شد.')
        todo.append((bak,p))
    for bak,p in todo:
        if bak:os.replace(bak,p)
        else:p.unlink()
    manifest.unlink()
    (folder/'translation.json').unlink(missing_ok=True)
    folder.rmdir()
    return {'restored':True}

def install(root,changes,cat):
    check(changes)
    folder=root/BACKUP
    inventory=[]
    for p,out in changes.items():
        check(p.resolve()==p and p.is_relative_to(root))
        rel=str(p.relative_to(root))
        old=cat.inputs.get(rel) if cat.kind=='unity' else None
        check((old and digest(p)==old) or (not old and not p.exists() and p.name==PATCH))
        inventory.append([rel,old,digest(out)])
    folder.mkdir()
    (folder/'inventory.json').write_text(json.dumps(inventory),'utf-8')
    try:
        for i,(p,out) in enumerate(changes.items()):
            if inventory[i][1]:os.replace(p,folder/f'{i}.bak')
            else:p.parent.mkdir(exist_ok=True)
            os.replace(out,p)
    except Exception:
        restore_archive(root)
        raise

def execute(root,kind,op,q):
    root=root.resolve()
    if op in ('arceditread','arceditwrite'):
        exts={'.assets','.bundle','.unity3d'} if kind=='unity' else {'.pak','.locres','.ttf','.otf','.ufont'}
        return revise(root,root/BACKUP,op,q,lambda p,o,d:execute(p,kind,o,d),lambda:candidates(root,exts))
    if op=='arcundo':return restore_archive(root)
    check(not (root/BACKUP).exists(),'اول نسخهٔ اصلی را بازگردان.')
    reader={'unity':unity,'ue':ue}[kind]
    if op=='arcread':
        cat=Catalog(kind)
        reader(root,cat,None)
        check(cat.rows,'متن انگلیسی سازگار پیدا نشد. این نسخه از بازی هنوز پشتیبانی نمی‌شود.')
        check(cat.faces,f'{len(cat.rows)} متن پیدا شد ولی فونت قابل جایگزینی پیدا نشد. هیچ فایلی تغییر نکرد.')
        return dict(rows=cat.rows,fonts=len(cat.faces),stamp=cat.stamp(),skipped=cat.skipped)
    check(op=='arcapply' and isinstance(q['values'],list))
    cat=Catalog(kind,q['values'])
    with tempfile.TemporaryDirectory(dir=root,prefix='.steampod-stage-') as temp:
        changes=reader(root,cat,Path(temp))
        check(cat.rows and cat.faces and len(cat.rows)==len(cat.values) and q['stamp']==cat.stamp(),'محتوای بازی عوض شده است. دوباره اسکن کن.')
        check(any(re.search('[آ-ی]',s) for s in cat.values),'خروجی فارسی نیست.')
        install(root,changes,cat)
        if q.get('cache'):
            try:(root/BACKUP/'translation.json').write_text(json.dumps({'cache':q['cache']}))
            except Exception:
                restore_archive(root)
                raise
    return dict(installed=len(cat.rows))

if __name__=='__main__':
    import contextlib
    try:
        with contextlib.redirect_stdout(sys.stderr):
            answer=execute(Path(sys.argv[1]),sys.argv[3],sys.argv[2],json.load(sys.stdin.buffer))
    except Exception as error:answer={'error':str(error) or type(error).__name__}
    print(json.dumps(answer))
