"""Stage versioned rc.53 assets without touching the live installation."""
from argparse import ArgumentParser
from hashlib import sha256
from pathlib import Path

parser = ArgumentParser(description=__doc__)
parser.add_argument("entry", type=Path, help="New API index.b8a8158928.js")
parser.add_argument("services", type=Path, help="Studio services directory")
parser.add_argument("output", type=Path, help="New staging directory")
args = parser.parse_args()

entry = args.entry.read_bytes()
if sha256(entry).hexdigest() != "c0261a1e749647d1dc30660206684ac1ae3773803fdf04e45826bfcd43e61e32":
    raise SystemExit("Unexpected rc.53 entry bundle")
for chunk in (b"580d9cd12d", b"711f9b6d48"):
    entry = entry.replace(chunk, chunk + b".av1")

original = (args.services / "index.js").read_bytes()
html = (args.services / "index.html").read_bytes()
version = sha256(original).hexdigest()[:12].encode()
prefix = b"/studio-v2/services/index.js?v="
if html.count(prefix + version) != 1:
    raise SystemExit("Studio HTML and JS versions do not match")


def patch_audio(s):
    def change(a, b):
        nonlocal s
        if s.count(a) != 1:
            raise SystemExit("Unexpected Studio code near " + a)
        s = s.replace(a, b)

    change('function audioRate(model){','''function audioRate(model,detail=false){
  const row=model?.secondRate;
  if(row && Number.isFinite(row.base)){
    const base="基础价 "+row.base+"/秒";
    if(!Number.isFinite(row.total))return base;
    const total=row.total+" 额度/秒";
    return detail?base+" · "+total:total;
  }''')
    change('const [ids,songs]=await Promise.all([','const [ids,songs,catalog]=await Promise.all([')
    change('yt("/music/models",{signal}).catch(()=>[])\n  ]);','''yt("/music/models",{signal}).catch(()=>[]),
    yt("/model-plaza",{signal:AbortSignal.any && AbortSignal.timeout && signal
      ? AbortSignal.any([signal,AbortSignal.timeout(4500)]) : signal}).catch(()=>null)
  ]);
  const audioGroup=catalog?.groups?.find?.(g=>g.id===97 && g.kind==="audio");
  const seconds=new Map();
  for(const item of Array.isArray(audioGroup?.models)?audioGroup.models:[]){
    if(/^doubao-seed-audio-1-5-(261128|cankaosheng)$/.test(item.name))
      seconds.set(item.name,item.prices?.find?.(p=>p.unit==="second"));
  }''')
    change('price:song?.price,speech:', 'price:song?.price,secondRate:seconds.get(id),speech:')
    change('audioRate(selectedAudio.value)','audioRate(selectedAudio.value,true)')
    change('m.name+" · "+audioRate(m)','m.name+" · "+audioRate(m,true)')
    return s


script = patch_audio(original.decode()).encode()
updated = sha256(script).hexdigest()[:12].encode()
args.output.mkdir()
(args.output / "index.b8a8158928.av1.js").write_bytes(entry)
(args.output / "index.js").write_bytes(script)
(args.output / "index.html").write_bytes(html.replace(prefix + version, prefix + updated))
