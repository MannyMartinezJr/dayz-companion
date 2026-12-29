"""Turns Bohemia's DayZ-Central-Economy files into the app's map data. Usage: build_data.py REPO OUT"""
import sys,re,json,os,numpy as np
import xml.etree.ElementTree as ET
from PIL import Image,ImageEnhance
repo,out=sys.argv[1:3]; M=repo+'/dayzOffline.chernarusplus/'; S=15360
here=os.path.dirname(os.path.abspath(__file__))
im=Image.open(repo+'/CETool/ChernarusPlus/map.png').convert('RGB')
im=ImageEnhance.Color(im.point(lambda v:min(255,int((v/255)**.72*255*1.45)))).enhance(1.05)
im.save(out+'/map.jpg',quality=92)
n=4096*4096
b=open(M+'areaflags.map','rb').read()
assert len(b)==24+n*5
v=np.frombuffer(b,'u1',offset=24+4*n).reshape(4096,4096)[::-1]   # file starts in the south
# highest tier present wins, matching how the areas nest
rgba=np.zeros((4096,4096,4),'u1')
for bit,c in ((1,(80,170,255)),(2,(90,210,110)),(4,(255,190,60)),(8,(255,80,70))): rgba[(v&bit)>0]=(*c,255)
Image.fromarray(rgba[::2,::2]).quantize(8).save(out+'/tiers.png',optimize=True)
label={'VehicleOffroadHatchback':'Ada 4x4','VehicleCivilianSedan':'Olga 24','VehicleHatchback02':'Gunter 2','VehicleSedan02':'Sarka 120','VehicleTruck01':'M3S truck','VehicleOffroad02':'M1025 Humvee','VehicleMotorbike':'Motorbike','VehicleBoat':'Boat'}
veh={}
for e in ET.parse(M+'cfgeventspawns.xml').getroot():
    k=e.get('name')
    if k.startswith('Vehicle'):
        p=[[round(float(q.get('x'))),round(float(q.get('z')))] for q in e.findall('pos')]
        if p: veh[label[k]]=p
json.dump(veh,open(out+'/vehicles.json','w'),separators=(',',':'))
g=[[round(float(x)),round(float(z))] for x,z in re.findall(r'pos="(\S+) \S+ (\S+)"',open(M+'mapgrouppos.xml').read())]
pl=[]
for l in open(here+'/names.txt'):
    kind,rest=l.strip().split('|')
    for t in rest.split(';'):
        m=re.match(r'(.+) @(\d+),(\d+)$',t.strip())
        if m: pl.append([m[1],kind,int(m[2]),int(m[3])]); continue
        m=re.match(r'(.+) (\d{3}) (\d{3})$',t.strip()); pl.append([m[1],kind,int(m[2])*100+50,S-int(m[3])*100-50])
json.dump(pl,open(out+'/places.json','w'),separators=(',',':'))
# checks
G=np.array(g)
for nme,k,x,z in pl:
    if k in('city','village','military'):
        d=np.hypot(G[:,0]-x,G[:,1]-z).min()
        if d>200: print('no building near',nme,round(d))
sea=np.array(im.resize((1536,1536)))
print({k:len(p) for k,p in veh.items()},len(g),len(pl))
