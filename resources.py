"""Provision the Windows archive readers alongside the embedded interpreter."""
from pathlib import Path
import hashlib,sys,subprocess,zipfile,io,urllib.request
def prepare():
    target=Path('engine')
    deps=target/'readers'
    subprocess.check_call([sys.executable,'-m','pip','install','--no-compile','--platform','win_amd64','--python-version','3.12','--only-binary=:all:','--target',str(deps),'UnityPy==1.23.0'])
    archive=urllib.request.urlopen('https://github.com/trumank/repak/releases/download/v0.2.3/repak_cli-x86_64-pc-windows-msvc.zip',timeout=90).read()
    if hashlib.sha256(archive).hexdigest()!='6720d602144d75df477a99d5bedb6ea780997546afc335901d4937cafeaa73fa':
        sys.exit('repak checksum mismatch')
    with zipfile.ZipFile(io.BytesIO(archive)) as bundle:
        for item in ('repak.exe','LICENSE-APACHE','LICENSE-MIT'):
            bundle.extract(item,target)
    (target/'Vazirmatn.ttf').write_bytes(Path('Vazirmatn.ttf').read_bytes())
if __name__=='__main__':prepare()
