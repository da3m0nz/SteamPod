from PIL import ImageFont
from fontTools.ttLib import TTFont
import numpy as np
from scipy.ndimage import distance_transform_edt as dt
import struct,zlib
face=ImageFont.truetype('Vazirmatn.ttf',64,layout_engine=ImageFont.Layout.BASIC)
image=np.zeros((2048,4096),dtype=np.uint8)
x=y=1
bottom=1
entries=[]
for code in sorted(TTFont('Vazirmatn.ttf').getBestCmap()):
    if not (0x600<=code<=0x6ff or 0xfb50<=code<=0xfdff or 0xfe70<=code<=0xfefc):continue
    ch=chr(code)
    mask,(left,top)=face.getmask2(ch,mode='L',anchor='ls')
    if not all(mask.size):continue
    ink=np.pad(np.array(mask).reshape(mask.size[::-1])>=128,5)
    if not ink.any():continue
    h,w=ink.shape
    if x+w>=4096:x,y=1,bottom
    image[y:y+h,x:x+w]=np.clip(128+32*(dt(ink)-dt(~ink)),0,255)
    entries.append(struct.pack('<7fHBB',x,x+w,y,y+h,face.getlength(ch),left-5,face.getmetrics()[0]+top-5,code,0,0))
    bottom=max(bottom,y+h+1)
    x+=w+1
rgba=np.repeat(image[:bottom,:,None],4,axis=2)
rgba[:,:,3]=0
open('engine/vazir.z','wb').write(zlib.compress(struct.pack('<II',bottom,len(entries))+rgba.tobytes()+b''.join(entries),9))
print(len(entries),bottom)
