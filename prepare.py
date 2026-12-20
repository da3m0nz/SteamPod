"""Bundle the official isolated CPython runtime for Windows x64."""
import hashlib,sys,subprocess,urllib.request,zipfile,io
from pathlib import Path
root=Path('engine')
data=urllib.request.urlopen('https://www.python.org/ftp/python/3.12.10/python-3.12.10-embed-amd64.zip',timeout=90).read()
if hashlib.sha256(data).hexdigest()!='4acbed6dd1c744b0376e3b1cf57ce906f9dc9e95e68824584c8099a63025a3c3':
    sys.exit('Python archive mismatch')
with zipfile.ZipFile(io.BytesIO(data)) as z:z.extractall(root)
subprocess.check_call([sys.executable,'-m','pip','install','--no-compile','--target','engine','--only-binary=:all:','arabic-reshaper==3.0.0','python-bidi==0.4.2','six==1.17.0'])
from resources import prepare
prepare()
