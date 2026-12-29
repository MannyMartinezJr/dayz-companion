import numpy as np
from PIL import Image
from scipy import ndimage as nd
from scipy.signal import fftconvolve
from skimage import morphology as mo
lab=np.load('lab.npy');L,A,B=lab[...,0],lab[...,1],lab[...,2]
def norm(c):
    d=c-nd.gaussian_filter(c,10);return np.clip(d/(np.sqrt(nd.gaussian_filter(d*d,14))+.9),-2.5,2.5)
nL,nB=norm(L),-norm(B)
best=np.full(L.shape,-9.)
ln=8;r=13;y,x=np.mgrid[-r:r+1,-r:r+1]
for t in np.arange(32)*np.pi/32:
    u=x*np.cos(t)+y*np.sin(t);v=-x*np.sin(t)+y*np.cos(t);e=np.exp(-(u/ln)**2)
    def strip(o,w):
        g=e*np.exp(-(v-o)**2/2/w**2);return g/g.sum()
    K=[strip(0,.8),strip(3.6,1.1),strip(-3.6,1.1)];tot=0
    for c,w in((nL,1.),(nB,.7)):
        m,a,b=[fftconvolve(c,k,mode='same') for k in K]
        tot=tot+w*np.minimum(m-a,m-b)
    best=np.maximum(best,tot)
np.save('score2.npy',best);print(np.percentile(best,[50,80,90,95,98,99]))
v=np.clip(best/1.8*255,0,255).astype('u1')
Image.fromarray(v[1100//2:2700//2,400//2:2000//2]).resize((1200,1200)).save('s2a.png')
