import sys,subprocess
from pathlib import Path
w=Path(sys.argv[1])
n=[int(x) for x in sys.argv[2:]]
names=sorted(f.name for f in (w/f'poses{n[0]}').glob("*.png"))
assert len(names)==78
def load(folder):
 data=subprocess.check_output(["magick",*[str(w/f'poses{folder}'/f) for f in names],"-alpha","extract","-threshold","50%","-depth","1","gray:-"])
 step=384*384//8
 assert len(data)==step*len(names)
 return [int.from_bytes(data[i:i+step],'little') for i in range(0,len(data),step)]
a,b,c=map(load,n)
print('pose,metal_pixels,old_error,new_error')
for f,x,y,z in zip(names,a,b,c):
 if f.endswith('15.png'):assert not (x|y|z);continue
 assert x
 print(f,x.bit_count(),(x^y).bit_count(),(x^z).bit_count(),sep=',')
