from pathlib import Path
import sys,os,unittest,tempfile
sys.path.insert(0,str(Path(__file__).resolve().parent/'engine'))
import archives as ar
if os.name!='nt':ar.REPAK=Path(os.environ['REPAK']).resolve()
import UnityPy,struct
def make(objects):
    def le(fmt,*v):return struct.pack('<'+fmt,*v)
    data=b''
    metadata=b'2019.4.40f1\0'+le('i?i',19,False,len(objects))
    for kind,content in objects:metadata+=le('i?h',kind,False,-1)+bytes(16)
    metadata+=le('i',len(objects))
    for i,(kind,content) in enumerate(objects):
        metadata+=bytes(-len(metadata)%4)+le('qIIi',i+1,len(data),len(content),i)
        data+=content+bytes(-len(content)%8)
    metadata+=bytes(9)
    offset=20+len(metadata)
    offset+=-offset%16
    return struct.pack('>4I',len(metadata),offset+len(data),17,offset)+bytes(4)+metadata+bytes(offset-20-len(metadata))+data
def align(s):
    return struct.pack('<I',len(s))+s+bytes(-len(s)%4)

class Archives(unittest.TestCase):
    def setUp(self):
        t=tempfile.TemporaryDirectory()
        self.addCleanup(t.cleanup)
        self.root=Path(t.name).resolve()
    def test_unity(self):
        text=align(b'English')+align(b'{"title":"Hello {0}"}')
        font=UnityPy.load(make([(128,bytes(400))])).objects[0]
        data=font.read_typetree(check_read=False)
        data.update(m_Name='Arial',m_FontData=list(b'OTTO'+bytes(96)))
        path=self.root/'resources.assets'
        src=make([(49,text),(128,font.save_typetree(data))])
        path.write_bytes(src)
        info=ar.execute(self.root,'unity','arcread',{})
        self.assertEqual(info['rows'],[['title','Hello {0}']])
        info['values']=['سلام {0}']
        ar.execute(self.root,'unity','arcapply',info)
        objects=UnityPy.load(path.read_bytes()).objects
        self.assertIn(ar.visual('سلام {0}'),objects[0].read_typetree()['m_Script'])
        self.assertEqual(bytes(objects[1].read_typetree()['m_FontData']),ar.FONT)
        edit=ar.execute(self.root,'unity','arceditread',{})
        edit['values']=['درود {0}']
        ar.execute(self.root,'unity','arceditwrite',edit)
        obj=UnityPy.load(path.read_bytes()).objects[0]
        self.assertIn(ar.visual('درود {0}'),obj.read_typetree()['m_Script'])
        ar.execute(self.root,'unity','arcundo',{})
        self.assertEqual(src,path.read_bytes())
    def test_ue(self):
        src=self.root/'fixture'
        rel='Frostpunk2/Content/Localization/Game/en/Game.locres'
        typ='Frostpunk2/Content/Fonts/Example-Regular.ttf'
        def write(name,b):
            p=src/name
            p.parent.mkdir(parents=True,exist_ok=True)
            p.write_bytes(b)
        header=ar.MAGIC+b'\3'+struct.pack('<qii',33,0,0)
        write(rel,header+struct.pack('<ii',1,6)+b'Hello\0'+struct.pack('<i',1))
        write(typ,b'OTTO'+bytes(96))
        d=self.root/'Frostpunk2/Content/Paks'
        d.mkdir(parents=True)
        path=d/'pakchunk0-Windows.pak'
        ar.pak('pack','--version','V11',src,path)
        import shutil
        shutil.rmtree(src)
        old=path.read_bytes()
        info=ar.execute(self.root,'ue','arcread',{})
        self.assertEqual(info['rows'][0][1],'Hello')
        info['values']=['سلام']
        ar.execute(self.root,'ue','arcapply',info)
        out=d/'~mods'/ar.PATCH
        self.assertIn('سلام'.encode('utf-16le'),ar.pak('get',out,rel))
        self.assertEqual(ar.pak('get',out,typ),ar.FONT)
        edit=ar.execute(self.root,'ue','arceditread',{})
        edit['values']=['درود']
        ar.execute(self.root,'ue','arceditwrite',edit)
        self.assertIn('درود'.encode('utf-16le'),ar.pak('get',out,rel))
        ar.execute(self.root,'ue','arcundo',{})
        self.assertFalse(out.exists())
        self.assertEqual(old,path.read_bytes())
    def test_tables(self):
        c=ar.Catalog('unity',['شهر','پرنده'])
        a={'m_LocaleId':{'m_Code':'en'},'m_TableData':[{'m_Id':1,'m_Localized':'City'}]}
        b={'mSource':{'mLanguages':[{'Code':'de'},{'Code':'en'}],'mTerms':[{'Languages':['Vogel','Bird']}]}}
        for t in (a,b):ar.mono(t,c)
        self.assertEqual(a['m_TableData'][0]['m_Localized'],ar.visual('شهر'))
        self.assertEqual(b['mSource']['mTerms'][0]['Languages'],['Vogel',ar.visual('پرنده')])
if __name__=='__main__':unittest.main()
