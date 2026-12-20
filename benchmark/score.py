"""Recompute CPU-run speed and single-reference chrF using sacrebleu."""
import json, statistics, re, unicodedata
from pathlib import Path
from sacrebleu.metrics import CHRF
here=Path(__file__).resolve().parent
def norm(text):
    text=unicodedata.normalize('NFC',text).translate(str.maketrans('يك0123456789','یک۰۱۲۳۴۵۶۷۸۹'))
    return re.sub(r'@@[۰-۹]+@@|[\u200c\u200f]','',text).strip()
def summarize(path):
    rows=json.loads(path.read_text())
    words=sum(len(r['source'].split()) for r in rows)
    elapsed=sum(r['seconds'] for r in rows)
    speed=60*words/elapsed
    score=CHRF().corpus_score([norm(r['translation']) for r in rows],[[norm(r['reference']) for r in rows]]).score
    return dict(model=path.stem,words=words,seconds=round(elapsed,2),words_per_minute=round(speed,1),
        tokens_per_second=round(sum(r['tokens'] for r in rows)/sum(r['decode_seconds'] for r in rows),2),
        valid=sum(r['valid'] for r in rows),median_seconds=round(statistics.median(r['seconds'] for r in rows),2),
        chrF=round(score,2),hours_100k=round(100000/speed/60,1))
if __name__=='__main__':
    for name in ('1.7b','4b-instruct','8b'):
        path=here/(name+'.json')
        if path.is_file():print(summarize(path))
