import sys;sys.path.insert(0,__import__('os').path.dirname(__file__))
import cv2,numpy as np,os,re,time
from concurrent.futures import ThreadPoolExecutor
import sign
from sign import tess,match,key,tr
def cands(im):
    """sign-like panels: a fairly even patch, wider than tall, with its own tilt"""
    H,W=im.shape[:2];g=cv2.cvtColor(im,cv2.COLOR_BGR2GRAY);out=[]
    hsv=cv2.cvtColor(im,cv2.COLOR_BGR2HSV)
    ms=[cv2.adaptiveThreshold(cv2.GaussianBlur(g,(5,5),0),255,1,0,b,-5) for b in(41,81,141)]
    ms+=[cv2.threshold(g,t,255,0)[1] for t in(60,80,100,130)]
    ms.append(((hsv[...,0]>95)&(hsv[...,0]<125)&(hsv[...,1]>70)&(hsv[...,2]>70)).astype('u1')*255)
    for m in ms:
        m=cv2.morphologyEx(cv2.morphologyEx(m,cv2.MORPH_CLOSE,np.ones((3,5))),cv2.MORPH_OPEN,np.ones((5,5)))
        for k in cv2.findContours(m,cv2.RETR_EXTERNAL,cv2.CHAIN_APPROX_SIMPLE)[0]:
            x,y,w,h=cv2.boundingRect(k)
            if not(70<w<900 and 28<h<450 and 1.4<w/h<7 and y<H*.8) or cv2.contourArea(cv2.convexHull(k))<.6*w*h:continue
            # tilt of the long edges, from the outline
            p=k[:,0].astype(float);xs=np.linspace(x+w*.1,x+w*.8,12);t=[];b=[]
            for u in xs:
                c=p[np.abs(p[:,0]-u)<w*.05]
                if len(c)>1:t.append((u,c[:,1].min()));b.append((u,c[:,1].max()))
            if len(t)<6:
                hull=cv2.convexHull(k);r=cv2.minAreaRect(hull);a=r[2] if r[1][0]>=r[1][1] else r[2]-90;s1=s2=np.tan(np.radians(a))
                if abs(s1)>.35:continue
                pt=(x+w/2,y+max(0,-0));T=lambda u:y+ (abs(s1)*w/2)+s1*(u-x-w/2);B=lambda u:y+h-(abs(s1)*w/2)+s1*(u-x-w/2)
            else:
                f1,f2=np.polyfit(*np.array(t).T,1),np.polyfit(*np.array(b).T,1)
                if abs(f1[0])>.35 or abs(f2[0])>.35:continue
                T,B=(lambda u,f=f1:np.polyval(f,u)),(lambda u,f=f2:np.polyval(f,u))
            q=np.array([[x,T(x)-1],[x+w,T(x+w)-1],[x+w,B(x+w)+1],[x,B(x)+1]],'f4')
            if (q[3,1]-q[0,1])<20 or (q[2,1]-q[1,1])<20:continue
            if any(np.abs(q-o).max()<5 for o in out):continue
            out.append(q)
    return out
def read(im,q):
    w=q[1,0]-q[0,0];h=(q[3,1]-q[0,1]+q[2,1]-q[1,1])/2;k=200/h;W=int(min(w*k,1100));H=200
    s=cv2.warpPerspective(im,cv2.getPerspectiveTransform(q,np.array([[0,0],[W,0],[W,H],[0,H]],'f4')),(W,H),flags=cv2.INTER_CUBIC)
    g=cv2.cvtColor(s,cv2.COLOR_BGR2GRAY)
    blue=np.median(s[...,0].astype(int)-s[...,2])>25 and np.percentile(s[...,2],97)>150
    if g.std()<4:return []
    L=[]
    if blue:
        r=s[...,2];hi=np.percentile(r,99)
        for t in(.8,.88):
            y=np.where(r>hi*t,0,255).astype('u1')
            for sc in(.65,1):L+=tess(cv2.copyMakeBorder(cv2.resize(y[6:-6,10:-10],None,fx=sc,fy=sc,interpolation=cv2.INTER_AREA),15,15,15,15,cv2.BORDER_CONSTANT,value=255),6).splitlines()
    else:
        z=g[4:-4,4:-4].astype(float);y=np.clip((z/cv2.GaussianBlur(z,(0,0),25)-.55)/.5*255,0,255).astype('u1')
        L=tess(cv2.copyMakeBorder(y,15,15,15,15,cv2.BORDER_CONSTANT,value=255),6).splitlines()
    return [l.strip() for l in L if len(l.strip())>3]
def run(f,scale=1):
    im=cv2.imread(f)
    if scale!=1:im=cv2.resize(im,None,fx=scale,fy=scale,interpolation=cv2.INTER_AREA)
    t=time.time();qs=cands(im)
    with ThreadPoolExecutor(4) as e:R=list(e.map(lambda q:read(im,q),qs))
    best={}
    for q,L in zip(qs,R):
        for l in L:
            m=match(l)
            if m:
                alt=re.search(r'(\d{2,3})\s*м\b',' '.join(L));v=(m[0],l,'alt '+alt[1] if alt and not re.search('км',' '.join(L)) else '')
                if v[0]>best.get(m[1],(0,))[0]:best[m[1]]=v
    print(os.path.basename(f),'x',scale,len(qs),'panels',round(time.time()-t,1),'s');[print('  ',k,v) for k,v in best.items()]
if __name__=='__main__':
    for f in sys.argv[1:]:
        for s in(1,.7):run(f,s)
