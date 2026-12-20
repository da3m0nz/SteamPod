"""Benchmark local SteamPod models. Usage: python benchmark/run.py 1.7b 4b-instruct 8b"""
import json,sys,time,urllib.request,os,re
from pathlib import Path
here=Path(__file__).resolve().parent
lines=json.loads((here/'lines.json').read_text())
system=re.search(r'"system": "([^"]+)"',(here.parent/'main.go').read_text()).group(1)
base=os.getenv('BENCH_URL','http://127.0.0.1:11434')
def generate(m,s):
    opts={'model':'qwen3:'+m,'system':system,'prompt':'Game and terminology: SteamPod\nPrevious line (context only): \nCurrent subtitle: '+s,'stream':False,'think':False,'options':{'temperature':0.2,'seed':42,'num_predict':128}}
    start=time.perf_counter()
    with urllib.request.urlopen(urllib.request.Request(base+'/api/generate',json.dumps(opts).encode(),{'Content-Type':'application/json'}),timeout=180) as f:r=json.load(f)
    t=r['response'].strip()
    return dict(source=s,translation=t,seconds=round(time.perf_counter()-start,4),tokens=r['eval_count'],decode_seconds=r['eval_duration']/1e9,valid=(r.get('done_reason')!='length' and '\n' not in t and bool(t) and re.findall(r'@@\d+@@',s)==re.findall(r'@@\d+@@',t)))
for m in sys.argv[1:]:
    print(m,generate(m,'Good morning.'),flush=True)
    results=[]
    for s,ref in lines:
        row=generate(m,s)
        row['reference']=ref
        print(row['seconds'],row['translation'],flush=True)
        results.append(row)
    (here/(m+'.json')).write_text(json.dumps(results,ensure_ascii=False,indent=2))
    urllib.request.urlopen(urllib.request.Request(base+'/api/generate',json.dumps(dict(model='qwen3:'+m,keep_alive=0)).encode())).read()
