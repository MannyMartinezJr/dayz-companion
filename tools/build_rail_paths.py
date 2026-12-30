# Railway and footpaths from Bohemia's piece positions and headings.
import re,glob,numpy as np,pickle,itertools
from scipy.spatial import cKDTree
import sys;D=sys.argv[1].rstrip('/')+'/'   # DayZ-Central-Economy/dayzOffline.chernarusplus
T=''.join(open(g).read() for g in sorted(glob.glob(D+'mapgroupcluster*.xml')))
LEN=dict(Rail1=25,Rail2=25,Rail3=40,Rail4=25,Rail5=25,Rail6=20,Rail7=20,Rail8=25,Rail9=25,PathD10=9,PathR10=9,PathDCurve=9,PathRCurve=9,PathD30=25,PathR30=25)
def load(k):
    r=[(n,float(x),float(z),float(a)) for n,x,z,a in re.findall(r'name="(%s\w+)" pos="(\S+) \S+ (\S+)" a="(\S+)"'%k,T)]
    seen=set();o=[]
    for q in r:
        key=(q[0],round(q[1],1),round(q[2],1))
        if key not in seen:seen.add(key);o.append(q)
    print(k,len(r),'unique',len(o));C=np.array([q[1:3] for q in o]);h=np.radians(90-np.array([q[3] for q in o]));u=np.stack([np.sin(h),np.cos(h)],1);l=np.array([LEN[q[0]] for q in o])[:,None]/2
    return C,u,l
def build(k,steps,minlen):
    C,u,l=load(k);n=len(C);e=np.concatenate([C-u*l,C+u*l]);out=np.concatenate([-u,u])   # end i and i+n belong to piece i
    link={}
    for dist,dev,lat in steps:
        free=np.array([i for i in range(2*n) if i not in link]);t=cKDTree(e[free]);pr=[]
        for a,b in t.query_pairs(dist,output_type='ndarray'):
            a,b=free[a],free[b]
            if a%n==b%n:continue
            v=e[b]-e[a];d=np.hypot(*v);bend=np.degrees(np.arccos(np.clip(-out[a]@out[b],-1,1)))
            if bend>dev:continue
            if d>lat and np.degrees(np.arccos(np.clip(v@out[a]/d,-1,1)))>dev:continue
            pr.append((d+bend*.15,a,b))
        for s,a,b in sorted(pr):
            if a in link or b in link:continue
            link[a]=b;link[b]=a
        print('  within',dist,'joined',len(link)//2)
    seen=set();L=[]
    def walk(i,end):         # leave piece i through `end`
        w=[]
        while True:
            w.append(('e',end))
            if end not in link:return w
            j=link[end];p=j%n
            if p in seen:return w
            seen.add(p);w.append(('e',j));w.append(('c',p));end=j+n if j<n else j-n
    for i in range(n):
        if i in seen or (i in link and i+n in link):continue
        seen.add(i);st=i+n if i in link and i+n not in link else i
        if i not in link:a,b=i,i+n
        else:a,b=i+n,i
        w=[('e',a),('c',i)]+walk(i,b);L.append(w)
    for i in range(n):
        if i not in seen:seen.add(i);L.append([('c',i)]+walk(i,i+n))
    R=[]
    for w in L:
        p=np.array([e[j] if t=='e' else C[j] for t,j in w]);keep=[0]+[i for i in range(1,len(p)) if np.hypot(*(p[i]-p[i-1]))>.5];p=p[keep]
        if len(p)>1 and np.hypot(*np.diff(p,axis=0).T).sum()>=minlen:R.append(p)
    print('  lines',len(R),'km',sum(np.hypot(*np.diff(p,axis=0).T).sum() for p in R)/1000);return R,C
if __name__=='__main__':
    rail=build('Rail',[(3,12,3),(8,15,5),(45,14,6)],20)
    path=build('Path',[(5,60,5),(9,75,9),(20,60,8)],20)
    pickle.dump(dict(rail=rail[0],path=path[0],railC=rail[1],pathC=path[1]),open('pieces.pkl','wb'))
