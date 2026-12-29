"""Traces roads. Usage, from a work folder that holds the detector output: trace_roads.py WORK REPO OUT"""
import sys,numpy as np,json,pickle,re,glob,collections
from PIL import Image,ImageDraw
from scipy import ndimage as nd
from scipy.spatial import Delaunay
from skimage.graph import MCP_Geometric
from skimage import morphology as mo
from concurrent.futures import ProcessPoolExecutor
N=2048;S=15360/N
s1=np.load('score.npy');s2=np.clip(np.load('score2.npy'),0,1.4)
col=np.argmax(s2[640:820,680:700].sum(0))+680;print('seam col',col)
s2[610:830,col-1:col+2]=0;s1=s1.copy();s1[610:830,col-2:col+3]*=.2
R=sys.argv[2]+'/dayzOffline.chernarusplus/'
rail=np.array([(float(x),float(z)) for g in glob.glob(R+'mapgroupcluster*.xml') for x,z in re.findall(r'name="Rail\d" pos="(\S+) \S+ (\S+)"',open(g).read())])
rm=np.zeros((N,N),bool);rm[((15360-rail[:,1])/S).astype(int),(rail[:,0]/S).astype(int)]=1
rd=nd.distance_transform_edt(~rm)
score=(s2/.5)**.7+.22*np.clip(s1,0,1.6)
score=np.where(rd<1.6,score*.3,score)
cost=1/(.05+(score/1.3)**1.7)
pl=[p for p in json.load(open(sys.argv[3]+'/places.json')) if p[1] in('city','village','military')]
P=np.array([[(15360-p[3])/S,p[2]/S] for p in pl]).astype(int)
for i,(r,c) in enumerate(P):
    r0,c0=max(r-14,0),max(c-14,0);w=score[r0:r+15,c0:c+15];k=np.unravel_index(w.argmax(),w.shape);P[i]=r0+k[0],c0+k[1]
E=set()
for t in Delaunay(P).simplices:
    for a,b in((0,1),(1,2),(0,2)):
        i,j=sorted((t[a],t[b]))
        if np.hypot(*(P[i]-P[j]))*S<5000:E.add((int(i),int(j)))
def trace(i):
    js=[j for a,j in E if a==i];m=MCP_Geometric(cost);m.find_costs([tuple(P[i])],[tuple(P[j]) for j in js])
    return [np.array(m.traceback(tuple(P[j]))) for j in js]
if __name__=='__main__':
    with ProcessPoolExecutor(4) as ex:allp=[q for r in ex.map(trace,sorted({e[0] for e in E})) for q in r]
    net=np.zeros((N,N),bool)
    for q in allp:net[q[:,0],q[:,1]]=1
    # clear line fragments elsewhere, plus car spawn points, join the network by their best route
    sk=mo.skeletonize(s2>.28)&(rd>3);lb,k=nd.label(sk,np.ones((3,3)));sz=np.bincount(lb.ravel());mean=nd.mean(s2,lb,np.arange(k+1))
    ends=[]
    for i in np.where((sz>=26)&(mean>.4))[0]:
        if i==0:continue
        w=np.argwhere(lb==i);ext=np.ptp(w,axis=0).max()
        if ext<20:continue
        far=w[np.argmax(((w-w.mean(0))**2).sum(1))];far2=w[np.argmax(((w-far)**2).sum(1))];ends+=[far,far2]
    veh=json.load(open(sys.argv[3]+'/vehicles.json'))
    ends+=[((15360-z)/S,x/S) for k_,v in veh.items() if k_!='Boat' for x,z in v]+[((15360-9310)/S,250/S)]
    m=MCP_Geometric(cost);m.find_costs(np.argwhere(net))
    for r,c in ends:
        q=np.array(m.traceback((int(min(r,N-1)),int(min(c,N-1)))))
        if len(q)>10:allp.append(q)
    occ=np.zeros((N,N),bool);seg=[]
    for q in allp:
        lab_,k=nd.label(~nd.binary_dilation(occ,iterations=2)[q[:,0],q[:,1]])
        for i in range(1,k+1):
            w=np.where(lab_==i)[0]
            if len(w)>=7:
                z=q[max(w[0]-4,0):w[-1]+5]
                sup=s2[z[:,0],z[:,1]];seg.append((z,sup,rd[z[:,0],z[:,1]]))
        occ[q[:,0],q[:,1]]=1
    pickle.dump((seg,score),open('seg3.pkl','wb'))
