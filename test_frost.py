from pathlib import Path
import sys,tempfile,unittest
from unittest.mock import patch
sys.path.insert(0,str(Path(__file__).resolve().parent/'engine'))
from frost import *

class Frost(unittest.TestCase):
    def setUp(self):
        tmp=tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root=Path(tmp.name).resolve()
        d=self.root/'data'
        d.mkdir()
        self.d=d
        def create(name,key,b):
            payload=zlib.compress(b,wbits=31)[:-8]
            (d/(name+'.dat')).write_bytes(b'keep'+payload)
            (d/(name+'.idx')).write_bytes(b'\0\2\1'+pack('Q',2)+pack('IQQQB',11,4,4,0,0)+pack('IQQQB',key,len(payload),len(b),4,1))
        create('localizations',0x781880b4,encode([(b'UI/City','City {0}'),(b'UI/Coal','Coal')]))
        create('common',nameid('fonts/josefin.ttf.binfont'),pack('4I',0x23f20ae4,9,1,1)+bytes(16384+16))
        self.orig=self.snapshot()
        info=run(self.root,'fpread',{})
        self.q={'stamp':info['stamp'],'values':['شهر {0}','زغال‌سنگ']}
    def snapshot(self):return {p.name:digest(p) for p in self.d.iterdir()}
    def test_install(self):
        run(self.root,'fpapply',self.q)
        def resource(stem,key):
            dat=self.d/(stem+'.dat')
            records=index(self.d/(stem+'.idx'),dat)[1]
            assert extract(dat,records[11])==b'keep'
            return extract(dat,records[key])
        rows=parse(resource('localizations',english))
        self.assertEqual(rows[0][1],'{0} ﺮﻬﺷ')
        raw=resource('common',nameid('fonts/josefin.ttf.binfont'))
        self.assertEqual(read('I',raw,8),(2,))
        p=self.d/'common.dat'
        saved=p.read_bytes()
        p.write_bytes(b'update')
        with self.assertRaises(ValueError):run(self.root,'fpundo',{})
        p.write_bytes(saved)
        run(self.root,'fpundo',{})
        self.assertEqual(self.snapshot(),self.orig)
    def test_revise(self):
        run(self.root,'fpapply',dict(self.q,cache='terms'))
        info=run(self.root,'fpeditread',{})
        self.assertEqual(info['cache'],'terms')
        self.assertEqual(info['stamp'],self.q['stamp'])
        info['values']=['شهر {0}','زغال']
        run(self.root,'fpeditwrite',info)
        dat=self.d/'localizations.dat'
        records=index(self.d/'localizations.idx',dat)[1]
        self.assertEqual(parse(extract(dat,records[english]))[1][1],visual('زغال'))
        with self.assertRaises(ValueError):run(self.root,'fpeditwrite',info)
        run(self.root,'fpundo',{})
        self.assertEqual(self.snapshot(),self.orig)
    def test_failure(self):
        original=os.replace
        def fail(a,b):
            if b==self.d/'common.idx' and a.name=='common.idx':raise PermissionError()
            original(a,b)
        with patch('os.replace',fail),self.assertRaises(PermissionError):run(self.root,'fpapply',self.q)
        self.assertEqual(self.orig,self.snapshot())
    def test_token(self):
        self.q['values'][0]='شهر'
        with self.assertRaises(ValueError):run(self.root,'fpapply',self.q)
        self.assertEqual(self.orig,self.snapshot())
    def test_mixed(self):
        self.assertIn('۱۲۳',visual('تعداد ۱۲۳ نفر'))
        self.assertIn('SteamPod',visual('شروع SteamPod'))
if __name__=='__main__':unittest.main()
