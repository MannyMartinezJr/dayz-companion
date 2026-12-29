import cv2,numpy as np,sys,json,re,subprocess,difflib,os,tempfile,time
from concurrent.futures import ThreadPoolExecutor
os.environ['OMP_THREAD_LIMIT']='1'
P=json.load(open(os.path.join(os.path.dirname(__file__),'../../web/data/places.json')))
T=dict(zip('абвгдеёжзийклмнопрстуфхцчшщъыьэюя','a b v g d e e zh z i y k l m n o p r s t u f kh ts ch sh shch - y - e yu ya'.split()))
tr=lambda s:''.join(T.get(c,c if c.isalnum() else '') for c in s.lower()).replace('-','')
key=lambda s:re.sub('[^a-z]','',re.sub(r'\(.*','',s).lower())
names={key(p[0]):p for p in P}
for extra in('miroslavl','kirovograd','primorsk'):names[extra]=[extra.title()+' (off the map)','off',None,None]
def quads(im):
    H,W=im.shape[:2];g=cv2.cvtColor(im,cv2.COLOR_BGR2GRAY);out=[]
    chans=[g,im[...,0],cv2.createCLAHE(3,(8,8)).apply(g)]
    for c in chans:
        for th in(cv2.adaptiveThreshold(cv2.GaussianBlur(c,(5,5),0),255,1,0,61,-6),cv2.threshold(c,0,255,cv2.THRESH_OTSU)[1],cv2.threshold(c,95,255,0)[1],cv2.threshold(c,125,255,0)[1]):
            cs,_=cv2.findContours(cv2.morphologyEx(th,cv2.MORPH_OPEN,np.ones((3,3))),cv2.RETR_LIST,cv2.CHAIN_APPROX_SIMPLE)
            for k in cs:
                r=cv2.minAreaRect(k);w,h=max(r[1]),min(r[1])
                if not(60<w<900 and 22<h<500 and 1.3<w/h<7):continue
                hull=cv2.convexHull(k)
                if cv2.contourArea(k)<.62*w*h or cv2.boundingRect(k)[1]>H*.85:continue
                a=cv2.approxPolyDP(hull,.04*cv2.arcLength(hull,True),True)
                q=a[:,0].astype('f4') if len(a)==4 else cv2.boxPoints(r)
                s=q.sum(1);d=q[:,0]-q[:,1];q=np.array([q[s.argmin()],q[d.argmax()],q[s.argmax()],q[d.argmin()]],'f4')
                if len(np.unique(q,axis=0))<4:continue
                if any(np.abs(q-o).max()<7 for o in out):continue
                out.append(q)
    return out
def flat(im,q):
    w=max(np.linalg.norm(q[1]-q[0]),np.linalg.norm(q[2]-q[3]));h=max(np.linalg.norm(q[3]-q[0]),np.linalg.norm(q[2]-q[1]))
    k=min(6,900/w);W,H=int(w*k),int(h*k)
    return cv2.warpPerspective(im,cv2.getPerspectiveTransform(q,np.array([[0,0],[W,0],[W,H],[0,H]],'f4')),(W,H),flags=cv2.INTER_CUBIC)
def tess(a,psm):
    f=tempfile.mktemp('.png');cv2.imwrite(f,a)
    t=subprocess.run(['tesseract',f,'-','-l','rus','--psm',str(psm)],capture_output=True,text=True).stdout;os.remove(f);return t
def read(im,q):
    s=flat(im,q);g=cv2.cvtColor(s,cv2.COLOR_BGR2GRAY)
    if g.std()<9:return []
    m=int(min(g.shape)*.04);g=g[m:-m or None,m:-m or None]
    dark=np.median(g)<g.mean()   # light letters on a dark sign
    v=s[m:-m or None,m:-m or None,2] if dark else g
    if dark:v=255-v
    v=cv2.normalize(v,None,0,255,cv2.NORM_MINMAX);vs=[v]
    if dark:vs.append(255-cv2.threshold(255-v,200,255,0)[1])
    L=[]
    for a in vs:
        L+=tess(cv2.copyMakeBorder(a,20,20,20,20,cv2.BORDER_CONSTANT,value=255),6).splitlines()
        if dark:
            h=a.shape[0]
            for i in range(3):L+=tess(cv2.copyMakeBorder(cv2.resize(a[i*h//3+4:(i+1)*h//3-4,:int(a.shape[1]*.66)],None,fx=.45,fy=.45),20,20,20,20,cv2.BORDER_CONSTANT,value=255),7).splitlines()
    return [l.strip() for l in L if len(l.strip())>3]
def match(l):
    w=key(tr(re.sub(r'[\d,.]+\s*(км|м|KM)?.*$','',l)))
    if len(w)<4:return None
    b=max(names,key=lambda n:difflib.SequenceMatcher(None,w,n).ratio());r=difflib.SequenceMatcher(None,w,b).ratio()
    return (round(r,2),names[b][0],l) if r>=.78 else None
def run(f):
    t=time.time();im=cv2.imread(f);qs=quads(im)
    with ThreadPoolExecutor(4) as e:R=list(e.map(lambda q:read(im,q),qs))
    best={}
    for q,L in zip(qs,R):
        for l in L:
            m=match(l)
            if m and m[0]>best.get(m[1],(0,))[0]:best[m[1]]=(m[0],l,[int(v) for v in q.mean(0)])
    print(os.path.basename(f),len(qs),'shapes',round(time.time()-t,1),'s');[print('  ',k,v) for k,v in best.items()]
if __name__=='__main__':
    for f in sys.argv[1:]:run(f)
