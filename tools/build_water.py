"""Traces rivers, streams, ponds and lakes into web/data/water.json.
Usage: build_water.py WATER_FRESH_TGA MAP_PNG OUT

WATER_FRESH_TGA: CETool/ChernarusPlus/layers/water-fresh.tga from Bohemia's DayZ-Central-Economy.
MAP_PNG: the satellite picture from the same place. Needs numpy, opencv, scipy, scikit-image, pillow.
water_guides.json says which marks belong to which stream ("fresh"), which riverbeds show only on
the satellite picture ("sat"), and which marks are left out ("skip"): pieces of a stream, or spots
where there is no water to be seen on any map.
"""
import sys,json,os
import numpy as np,cv2
from PIL import Image
from scipy import ndimage as nd
from skimage.graph import route_through_array
W=15360

def tga(path):                                    # run-length 8 or 24 bit, which Pillow can't open
    b=open(path,'rb').read(); w,h,n=b[12]|b[13]<<8,b[14]|b[15]<<8,b[16]//8; i=18+b[0]
    out=bytearray()
    while len(out)<w*h*n:
        c=b[i]; i+=1
        if c&128: out+=b[i:i+n]*((c&127)+1); i+=n
        else: k=(c+1)*n; out+=b[i:i+k]; i+=k
    a=np.frombuffer(bytes(out[:w*h*n]),'u1').reshape(h,w,n)
    return a if b[17]&32 else a[::-1]

def world(x,y,s): return [min(W,max(0,round(float((x+.5)*s),1))),min(W,max(0,round(float(W-(y+.5)*s),1)))]
def follow(cost,guide,s,tube,marks=None):
    p=np.array([[x/s-.5,(W-z)/s-.5] for x,z in guide]); h,w=cost.shape
    a=np.maximum(0,(p.min(0)-tube-4).astype(int)); b=np.minimum([w,h],(p.max(0)+tube+5).astype(int))
    t=np.zeros((b[1]-a[1],b[0]-a[0]),'u1'); cv2.polylines(t,[np.int32(np.round(p-a))],False,1,tube*2+1)
    sub=np.where(t>0,cost[a[1]:b[1],a[0]:b[0]],1e5)
    ends=[tuple(np.clip(np.round(q-a).astype(int)[::-1],0,np.array(t.shape)-1)) for q in(p[0],p[-1])]
    q=np.array(route_through_array(sub,*ends,fully_connected=True,geometric=True)[0])[:,::-1]+a
    if marks is not None: q=q[marks[q[:,1],q[:,0]]>0]                 # short gaps between marks become straight links, long ones stay open
    def smooth(r):
        qq=np.pad(r.astype(float),((3,3),(0,0)),'edge'); m=np.stack([np.convolve(qq[:,i],np.ones(7)/7,'valid') for i in(0,1)],1)
        m[0],m[-1]=r[0],r[-1]; return m
    out=[]
    for r in np.split(q,np.nonzero(np.abs(np.diff(q,axis=0)).max(1)>1)[0]+1):
        r=smooth(r)
        if out and np.hypot(*(r[0]-out[-1][-1]))*s<150: out[-1]=np.concatenate([out[-1],r])
        else: out.append(r)
    return [[world(x,y,s) for x,y in cv2.approxPolyDP(m.astype('f4')[:,None],4/s,False)[:,0]] for m in out if len(m)>1]

def main(fresh,sat,out):
    g=json.load(open(os.path.join(os.path.dirname(os.path.abspath(__file__)),'water_guides.json')))
    a=tga(fresh); f=(a.max(2)>0).astype('u1'); k=W/f.shape[0]
    d=cv2.distanceTransform(f,2,5); cost=np.where(f>0,1+2/(d+.5),9)
    near=cv2.dilate(f,np.ones((5,5)))
    m=np.array(Image.open(sat).convert('RGB')).astype('f4'); s=W/m.shape[0]
    R,G,B=[cv2.GaussianBlur(m[...,i],(0,0),.7) for i in range(3)]; bed=R+.9*B-.9*G
    bed=1/(.15+np.clip((bed-cv2.GaussianBlur(bed,(0,0),6))/8,0,1.5)**1.5)
    streams=sum([follow(cost,l,k,9,near) for l in g['fresh']]+[follow(bed,l,s,5) for l in g['sat']],[])
    lab,_=nd.label(cv2.morphologyEx(f,cv2.MORPH_OPEN,np.ones((10,10),'u1')),np.ones((3,3)))
    # small marks are 56 m squares around a pond, so they say where it is but not its shape
    dot=lambda x,z:[[round(x+18*np.cos(t),1),round(z+18*np.sin(t),1)] for t in np.arange(0,6.28,np.pi/6)]
    ponds=[dot(*p) for p in g['dots']]; skip=np.array(g['skip'])
    for i,w in enumerate(nd.find_objects(lab),1):
        b=lab[w]==i; cy,cx=nd.center_of_mass(b); x,z=(w[1].start+cx+.5)*k,W-(w[0].start+cy+.5)*k
        if np.hypot(*(skip-[x,z]).T).min()<12: continue
        if b.sum()*k*k<4500: ponds.append(dot(x,z)); continue
        e=cv2.GaussianBlur(np.pad(b,6).astype('f4'),(0,0),2)>.62
        for c in cv2.findContours(e.astype('u1'),cv2.RETR_EXTERNAL,cv2.CHAIN_APPROX_NONE)[0]:
            c=cv2.approxPolyDP(c,1,True)[:,0]
            if len(c)>2: ponds.append([world(x+w[1].start-6,y+w[0].start-6,k) for x,y in c])
    json.dump({'streams':streams,'ponds':ponds},open(out+'/water.json','w'),separators=(',',':'))
    print(len(streams),'streams',len(ponds),'ponds and lakes')
if __name__=='__main__': main(*sys.argv[1:4])
