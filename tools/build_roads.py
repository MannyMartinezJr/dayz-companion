"""Last step of the road trace: turns the traced pieces and Bohemia's path and rail positions into lines.json, and draws the simple background."""
import sys,json,pickle,re,glob,numpy as np
from PIL import Image
from scipy import ndimage as nd
from scipy.spatial import cKDTree
from scipy.sparse import coo_matrix
from scipy.sparse.csgraph import minimum_spanning_tree
from skimage.measure import approximate_polygon
work,repo,out=sys.argv[1:4];N=2048;S=15360/N
M=repo+'/dayzOffline.chernarusplus/'
def km(ls):return round(sum(np.hypot(*np.diff(np.array(l),axis=0).T).sum() for l in ls)/1000,1)
# the sea, from its colour
lab=np.load(work+'/lab.npy');L,A,B=[nd.gaussian_filter(lab[...,i],1.5) for i in range(3)]
m=nd.binary_opening(B<-1.75*A,iterations=2);w,_=nd.label(m);sea=w==w[1950,1900]
sea=nd.binary_closing(np.pad(sea,8,mode='edge'),iterations=4)[8:-8,8:-8]
deep=nd.binary_erosion(sea,iterations=1)
seg,_=pickle.load(open(work+'/seg3.pkl','rb'));roads=[];faint=[]
def runs(c):
    b=np.r_[0,np.flatnonzero(np.diff(c))+1,len(c)];return [(b[i],b[i+1],c[b[i]]) for i in range(len(b)-1)]
for z,sup,rd in seg:
    u=nd.uniform_filter1d(sup,31,mode='nearest');c=np.where(u>.35,2,np.where(u>.2,1,0))
    for a,b,v in runs(c):                     # absorb short dips
        if b-a<14 and a>0 and b<len(c):c[a:b]=min(c[a-1],c[b])
    p=nd.gaussian_filter1d(z.astype(float),1.6,axis=0,mode='nearest');p[0],p[-1]=z[0],z[-1]
    for a,b,v in runs(c):
        if v==0 and a>0 and b<len(c) and b-a<60:v=1   # a gap between two clear stretches is probably still road
        y=z[a:b]
        if v==0 or b-a<5 or deep[y[:,0],y[:,1]].mean()>.25 or (np.minimum(y,N-1-y).min(1)<4).mean()>.5:continue
        q=approximate_polygon(p[a:min(b+1,len(p))],.45)
        (roads if v==2 else faint).append([[round(float((x+.5)*S)),round(float(15360-(r+.5)*S))] for r,x in q])
# short pieces that join nothing are often field edges, so call them possible, not certain
al=roads+faint;pt=[np.array(l,float) for l in al]
owner=np.concatenate([[i]*max(2,int(np.hypot(*np.diff(p,axis=0).T).sum()/15)) for i,p in enumerate(pt)])
def dense(p,n):
    t=np.r_[0,np.cumsum(np.hypot(*np.diff(p,axis=0).T))];u=np.linspace(0,t[-1],n);return np.stack([np.interp(u,t,p[:,0]),np.interp(u,t,p[:,1])],1)
D=np.concatenate([dense(p,max(2,int(np.hypot(*np.diff(p,axis=0).T).sum()/15))) for p in pt])
from scipy.sparse.csgraph import connected_components
e=owner[cKDTree(D).query_pairs(38,output_type='ndarray')]
_,cc=connected_components(coo_matrix((np.ones(len(e)),(e[:,0],e[:,1])),shape=(len(al),)*2),directed=False)
size=np.bincount(cc,weights=[km([l])*1000 for l in al])
faint=[l for i,l in enumerate(al) if (i>=len(roads) or size[cc[i]]<500) and size[cc[i]]>=200]
roads=[l for i,l in enumerate(al[:len(roads)]) if size[cc[i]]>=500]
def chain(pat,mx):
    P=np.array([(float(x),float(z)) for g in sorted(glob.glob(M+'mapgroupcluster*.xml')) for x,z in re.findall(r'name="(?:%s)" pos="(\S+) \S+ (\S+)"'%pat,open(g).read())])
    pr=cKDTree(P).query_pairs(mx,output_type='ndarray');d=np.hypot(*(P[pr[:,0]]-P[pr[:,1]]).T)+.01
    T=minimum_spanning_tree(coo_matrix((d,(pr[:,0],pr[:,1])),shape=(len(P),)*2)).tocoo();nb=[[] for _ in P]
    for i,j in zip(T.row,T.col):nb[i].append(j);nb[j].append(i)
    seen=set();L=[]
    for i in range(len(P)):
        if len(nb[i]) in(0,2):continue
        for j in nb[i]:
            if (i,j) in seen:continue
            l=[i,j]
            while len(nb[l[-1]])==2:l.append(next(k for k in nb[l[-1]] if k!=l[-2]))
            seen|={(l[0],l[1]),(l[-1],l[-2])}
            pts=P[l]
            if np.hypot(*np.diff(pts,axis=0).T).sum()>=30:L.append(approximate_polygon(pts,1.5).round().astype(int).tolist())
    return L
paths=chain(r'Path\w+',36);rail=chain(r'Rail\d',46)
json.dump(dict(roads=roads,faint=faint,paths=paths,rail=rail),open(out+'/lines.json','w'),separators=(',',':'))
print({k:(len(v),km(v)) for k,v in dict(roads=roads,faint=faint,paths=paths,rail=rail).items()})
# simple background: sea, forest and open land in flat colours
forest=nd.binary_closing(nd.binary_opening(L<13.5,iterations=1),iterations=1)
im=np.zeros((N,N,3));im[:]=(222,217,196);im[forest]=(176,196,150);im[sea]=(150,184,199)
im=np.stack([nd.gaussian_filter(im[...,i],.7) for i in range(3)],2)
Image.fromarray(im.astype('u1')).save(out+'/simple.jpg',quality=88)
print('B sea/land',B[1700,1900].round(1),B[1000,900].round(1),'L pct',np.percentile(L,[5,25,50,75]).round(1),'sea',sea.mean().round(3),'forest',forest.mean().round(3))
